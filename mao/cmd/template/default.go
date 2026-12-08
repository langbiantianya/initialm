package template

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"io/fs"
	"log/slog"
	"mao/assets"
	"mao/cmd/rules"
	"path"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

type DefaultTemplate struct {
	data map[string]any
	rule rules.RuleData
}

func NewTemplate(data map[string]any, rule rules.RuleData) Template {
	return DefaultTemplate{
		data: data,
		rule: rule,
	}
}

// NewTempate 保留旧调用名，避免迁移期间破坏已有调用方。
func NewTempate(data map[string]any, rule rules.RuleData) Template {
	return NewTemplate(data, rule)
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(typed)
	}
}

func renderTemplateString(name, source string, data map[string]any) (string, error) {
	parsed, err := template.New(name).
		Option("missingkey=error").
		Parse(source)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	if err := parsed.Execute(&result, data); err != nil {
		return "", err
	}
	return result.String(), nil
}

func pathMatches(filePath, rulePath string) bool {
	filePath = strings.TrimPrefix(filepath.ToSlash(filePath), "/")
	rulePath = strings.TrimPrefix(filepath.ToSlash(rulePath), "/")
	if rulePath == "" {
		return false
	}
	if filePath == rulePath {
		return true
	}
	matched, err := path.Match(rulePath, filePath)
	return err == nil && matched
}

func (t DefaultTemplate) renderText(fileData []byte, filePath string, data map[string]any) ([]byte, bool, error) {
	matched := false
	for _, variable := range t.rule.Variable {
		if (variable.Type != "" && variable.Type != rules.TypeText) || !pathMatches(filePath, variable.FilePath) {
			continue
		}
		parsed, err := template.New(variable.FilePath).
			Option("missingkey=error").
			Parse(string(fileData))
		if err != nil {
			return nil, true, fmt.Errorf("解析模板 %s 失败: %w", filePath, err)
		}
		var result strings.Builder
		if err := parsed.Execute(&result, data); err != nil {
			return nil, true, fmt.Errorf("渲染模板 %s 失败: %w", filePath, err)
		}
		fileData = []byte(result.String())
		matched = true
	}
	return fileData, matched, nil
}

func fileBytes(value any) ([]byte, error) {
	valueString := stringValue(value)
	if index := strings.Index(valueString, ","); strings.HasPrefix(valueString, "data:") && index >= 0 {
		valueString = valueString[index+1:]
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(valueString))
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

func generatedFileRule(rule rules.RuleData, filePath string) *rules.VariableRule {
	for index := range rule.Variable {
		variable := &rule.Variable[index]
		if variable.Type == rules.TypeGenerated && pathMatches(filePath, variable.FilePath) {
			return variable
		}
	}
	return nil
}

func inputFileRule(rule rules.RuleData, filePath string) *rules.VariableRule {
	for index := range rule.Variable {
		variable := &rule.Variable[index]
		if variable.Type == rules.TypeFile && pathMatches(filePath, variable.FilePath) {
			return variable
		}
	}
	return nil
}

func conditionMatches(rule rules.PathRule, data map[string]any) bool {
	if rule.WhenKey == "" {
		return true
	}
	value := stringValue(data[rule.WhenKey])
	for _, allowed := range rule.WhenValues {
		if value == allowed {
			return true
		}
	}
	return false
}

func (t DefaultTemplate) applyPathRule(relPath string, data map[string]any) (string, bool, error) {
	for _, pathRule := range t.rule.Path {
		if pathRule.Source == "" || !strings.Contains(relPath, pathRule.Source) {
			continue
		}
		if !conditionMatches(pathRule, data) {
			return "", false, nil
		}
		// 只带 whenKey/whenValues 的规则用于过滤路径，命中条件后保留原路径。
		if pathRule.Target == "" && pathRule.ValueKey == "" {
			continue
		}
		replacement := pathRule.Target
		if pathRule.ValueKey != "" {
			replacement = stringValue(data[pathRule.ValueKey])
			if replacement == "" {
				return "", false, fmt.Errorf("路径变量 %s 不能为空", pathRule.ValueKey)
			}
		}
		relPath = strings.ReplaceAll(relPath, pathRule.Source, replacement)
	}
	return relPath, true, nil
}

func cleanZipPath(relPath string) (string, error) {
	relPath = strings.ReplaceAll(relPath, "\\", "/")
	relPath = path.Clean(relPath)
	if relPath == "." {
		return "", nil
	}
	if strings.HasPrefix(relPath, "../") || relPath == ".." || strings.HasPrefix(relPath, "/") {
		return "", fmt.Errorf("非法 ZIP 路径: %s", relPath)
	}
	return relPath, nil
}

func writeZipBytes(zw *zip.Writer, header *zip.FileHeader, data []byte) error {
	writer, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = writer.Write(data)
	return err
}

func generatedFileMode(fileName string) fs.FileMode {
	baseName := path.Base(fileName)
	extension := strings.ToLower(path.Ext(baseName))
	if baseName == "gradlew" || extension == ".sh" || extension == ".py" {
		return 0o755
	}
	return 0o644
}

func dynamicItems(value any) ([]map[string]any, error) {
	switch items := value.(type) {
	case []map[string]any:
		return items, nil
	case []any:
		result := make([]map[string]any, 0, len(items))
		for index, item := range items {
			typed, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("动态文件第 %d 项不是对象", index+1)
			}
			result = append(result, typed)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("动态文件数据不是数组")
	}
}

func (t DefaultTemplate) GenZip() ([]byte, error) {
	data, err := t.processedData()
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	zw := zip.NewWriter(&buffer)
	templateRoot := fmt.Sprintf("template/%s", t.rule.FileName)
	writtenInputFiles := make(map[string]bool)
	dynamicTemplates := make(map[string]bool, len(t.rule.DynamicFiles))
	for _, dynamicFile := range t.rule.DynamicFiles {
		dynamicTemplates[dynamicFile.Template] = true
	}
	generatedAt := time.Now()

	err = fs.WalkDir(assets.StaticFs, templateRoot, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		sourceRelPath := strings.TrimPrefix(filePath, templateRoot+"/")
		if sourceRelPath == filePath {
			sourceRelPath = ""
		}
		if dynamicTemplates[sourceRelPath] {
			return nil
		}
		relPath, include, err := t.applyPathRule(sourceRelPath, data)
		if err != nil {
			return err
		}
		if !include {
			return nil
		}

		if entry.IsDir() {
			relPath, err = cleanZipPath(relPath)
			if err != nil {
				return err
			}
			if relPath != "" {
				_, err = zw.Create(relPath + "/")
			}
			return err
		}

		relPath, err = cleanZipPath(relPath)
		if err != nil {
			return err
		}

		fileData, err := assets.StaticFs.ReadFile(filePath)
		if err != nil {
			return err
		}

		hookEligible := false
		if variable := generatedFileRule(t.rule, sourceRelPath); variable != nil {
			fileData = []byte(stringValue(data[variable.Key]))
			hookEligible = true
		} else if variable := inputFileRule(t.rule, sourceRelPath); variable != nil {
			fileData, err = fileBytes(data[variable.Key])
			if err != nil {
				return fmt.Errorf("读取文件 %s 失败: %w", variable.Key, err)
			}
			writtenInputFiles[variable.FilePath] = true
		} else {
			var matched bool
			fileData, matched, err = t.renderText(fileData, sourceRelPath, data)
			if err != nil {
				return err
			}
			hookEligible = matched
		}

		if hookEligible {
			response, err := applyRenderFileHook(renderFileHookRequest{
				RuleFileName: t.rule.FileName,
				SourcePath:   sourceRelPath,
				TargetPath:   relPath,
				Content:      string(fileData),
				Values:       data,
				Rule:         t.rule,
			})
			if err != nil {
				return fmt.Errorf("文件 %s 的 JavaScript 钩子执行失败: %w", sourceRelPath, err)
			}
			if response.Skip {
				return nil
			}
			relPath, err = cleanZipPath(response.Path)
			if err != nil {
				return err
			}
			fileData = []byte(response.Content)
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Modified = generatedAt
		header.SetMode(generatedFileMode(relPath))
		header.Method = zip.Deflate
		slog.Default().Debug("GenZip", "file", relPath)
		return writeZipBytes(zw, header, fileData)
	})
	if err != nil {
		_ = zw.Close()
		return nil, err
	}

	for _, dynamicFile := range t.rule.DynamicFiles {
		items, err := dynamicItems(data[dynamicFile.ItemsKey])
		if err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("读取动态文件列表 %s 失败: %w", dynamicFile.ItemsKey, err)
		}
		templatePath := filepath.Join(templateRoot, filepath.FromSlash(dynamicFile.Template))
		source, err := assets.StaticFs.ReadFile(templatePath)
		if err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("读取动态文件模板 %s 失败: %w", dynamicFile.Template, err)
		}
		for index, item := range items {
			renderData := make(map[string]any, len(data)+1)
			for key, value := range data {
				renderData[key] = value
			}
			renderData["Env"] = item
			fileData, err := renderTemplateString(dynamicFile.Template, string(source), renderData)
			if err != nil {
				_ = zw.Close()
				return nil, fmt.Errorf("渲染动态文件 %s 第 %d 项失败: %w", dynamicFile.Template, index+1, err)
			}
			relPath, err := renderTemplateString(
				dynamicFile.PathTemplate,
				dynamicFile.PathTemplate,
				renderData,
			)
			if err != nil {
				_ = zw.Close()
				return nil, fmt.Errorf("渲染动态文件路径第 %d 项失败: %w", index+1, err)
			}
			relPath, include, err := t.applyPathRule(relPath, data)
			if err != nil {
				_ = zw.Close()
				return nil, err
			}
			if !include {
				continue
			}
			relPath, err = cleanZipPath(relPath)
			if err != nil {
				_ = zw.Close()
				return nil, err
			}
			header := &zip.FileHeader{
				Name:     relPath,
				Method:   zip.Deflate,
				Modified: generatedAt,
			}
			header.SetMode(generatedFileMode(relPath))
			if err := writeZipBytes(zw, header, []byte(fileData)); err != nil {
				_ = zw.Close()
				return nil, err
			}
		}
	}

	for _, variable := range t.rule.Variable {
		if variable.Type != rules.TypeFile || writtenInputFiles[variable.FilePath] {
			continue
		}
		relPath, include, err := t.applyPathRule(variable.FilePath, data)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		if !include {
			continue
		}
		relPath, err = cleanZipPath(relPath)
		if err != nil {
			_ = zw.Close()
			return nil, err
		}
		fileData, err := fileBytes(data[variable.Key])
		if err != nil {
			_ = zw.Close()
			return nil, fmt.Errorf("读取文件 %s 失败: %w", variable.Key, err)
		}
		header := &zip.FileHeader{
			Name:     relPath,
			Method:   zip.Deflate,
			Modified: generatedAt,
		}
		header.SetMode(generatedFileMode(relPath))
		if err := writeZipBytes(zw, header, fileData); err != nil {
			_ = zw.Close()
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (t DefaultTemplate) FileName() (string, error) {
	outputName := t.rule.OutputName
	if outputName == "" {
		outputName = "{{.ProjectName}}.zip"
	}
	data, err := t.processedData()
	if err != nil {
		return "", err
	}
	result, err := renderTemplateString("output-name", outputName, data)
	if err != nil {
		return "", err
	}
	return result, nil
}

func (t DefaultTemplate) B64Zip() (string, error) {
	zipData, err := t.GenZip()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(zipData), nil
}
