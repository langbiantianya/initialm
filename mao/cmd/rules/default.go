package rules

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"mao/assets"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

type DefaultRules struct {
	ruleData map[string]RuleData
}

var MaoRules Rules = &DefaultRules{
	map[string]RuleData{},
}

func init() {
	dir, err := assets.StaticFs.ReadDir("rules")
	if err != nil {
		panic(err)
	}
	for _, d := range dir {
		if !d.IsDir() && strings.ToLower(filepath.Ext(d.Name())) == ".json" {
			// 这里读取json
			filePath := filepath.Join("rules", d.Name())
			// 读取 JSON 文件内容
			content, err := assets.StaticFs.ReadFile(filePath)
			if err != nil {
				slog.Default().Error(fmt.Sprintf("读取文件%s失败", d.Name()), "err", err)
				continue
			}
			var ruleData RuleData
			if err := json.Unmarshal(content, &ruleData); err != nil {
				slog.Default().Error(fmt.Sprintf("反序列化%s失败", d.Name()), "err", err)
				continue // 处理 JSON 格式错误
			}
			name := ruleData.Name
			base := filepath.Base(d.Name())
			ext := filepath.Ext(base)
			ruleData.FileName = base[:len(base)-len(ext)]
			if ruleData.Version != 1 {
				panic(fmt.Sprintf("规则 %s 使用了不支持的版本 %d", d.Name(), ruleData.Version))
			}
			if err := validateRuleData(ruleData); err != nil {
				panic(fmt.Sprintf("规则 %s 校验失败: %v", d.Name(), err))
			}
			if _, err := fs.Stat(assets.StaticFs, filepath.Join("template", ruleData.FileName)); err != nil {
				panic(fmt.Sprintf("规则 %s 对应的模板目录不存在: %v", d.Name(), err))
			}
			if _, err := MaoRules.GetRules(name); err == nil {
				panic(fmt.Sprintf("规则名称 %s 重复", name))
			}

			MaoRules.AddRules(name, ruleData)
			slog.Default().Info(fmt.Sprintf("加载规则%s成功", d.Name()))
		}
	}
	slog.Default().Info("加载规则成功", "rules", MaoRules.GetAllRules())
}

func validateRuleData(rule RuleData) error {
	if rule.Name == "" {
		return fmt.Errorf("name 不能为空")
	}
	if rule.Group == "" {
		return fmt.Errorf("group 不能为空")
	}
	if rule.OutputName == "" {
		return fmt.Errorf("outputName 不能为空")
	}
	if len(rule.Components) == 0 {
		return fmt.Errorf("components 不能为空")
	}

	componentKeys := make(map[string]bool, len(rule.Components))
	for _, component := range rule.Components {
		if component.Label == "" {
			return fmt.Errorf("组件 %s 的 label 不能为空", component.Key)
		}
		if component.Key == "" {
			return fmt.Errorf("组件 key 不能为空")
		}
		if componentKeys[component.Key] {
			return fmt.Errorf("组件 key %s 重复", component.Key)
		}
		componentKeys[component.Key] = true

		switch component.Type {
		case "text", "password", "textarea", "file", "select", "checkbox", "sso-environments":
		default:
			return fmt.Errorf("组件 %s 的类型 %s 不受支持", component.Key, component.Type)
		}
		if err := validateConditions(component.When); err != nil {
			return fmt.Errorf("组件 %s 的 when 条件无效: %w", component.Key, err)
		}
		if component.Type == "select" || component.Type == "checkbox" {
			if len(component.Options) == 0 {
				return fmt.Errorf("组件 %s 的 options 不能为空", component.Key)
			}
			defaultCount := 0
			for _, option := range component.Options {
				if option.Label == "" || option.Value == "" {
					return fmt.Errorf("组件 %s 的 option.label 和 option.value 不能为空", component.Key)
				}
				if option.Default {
					defaultCount++
				}
				if err := validateConditions(option.When); err != nil {
					return fmt.Errorf("组件 %s 的 option %s 条件无效: %w", component.Key, option.Value, err)
				}
			}
			if component.Type == "select" && defaultCount > 1 {
				return fmt.Errorf("组件 %s 只能有一个默认选项", component.Key)
			}
		}
		if validator := component.Validate.ValidatorExpr; validator != nil && validator.Type != "pattern" {
			return fmt.Errorf("组件 %s 使用了不支持的校验类型 %s", component.Key, validator.Type)
		}
	}

	for _, variable := range rule.Variable {
		if variable.FilePath == "" {
			return fmt.Errorf("variable.filePath 不能为空")
		}
		switch variable.Type {
		case "", TypeText:
			if _, err := path.Match(variable.FilePath, ""); err != nil {
				return fmt.Errorf("变量 %s 的 filePath 通配符无效: %w", variable.FilePath, err)
			}
		case TypeFile, TypeGenerated:
			if variable.Key == "" {
				return fmt.Errorf("%s 类型的 %s 必须指定 key", variable.Type, variable.FilePath)
			}
			if strings.ContainsAny(variable.FilePath, "*?[") {
				return fmt.Errorf("%s 类型的 filePath 必须是具体路径: %s", variable.Type, variable.FilePath)
			}
		default:
			return fmt.Errorf("不支持的变量类型 %s", variable.Type)
		}
	}

	dynamicTemplates := make(map[string]bool, len(rule.DynamicFiles))
	for _, dynamicFile := range rule.DynamicFiles {
		if dynamicFile.Template == "" || dynamicFile.ItemsKey == "" || dynamicFile.PathTemplate == "" {
			return fmt.Errorf("dynamicFiles 的 template、itemsKey 和 pathTemplate 不能为空")
		}
		if strings.ContainsAny(dynamicFile.Template, "*?[") {
			return fmt.Errorf("dynamicFiles.template 必须是具体路径: %s", dynamicFile.Template)
		}
		if dynamicTemplates[dynamicFile.Template] {
			return fmt.Errorf("dynamicFiles.template %s 重复", dynamicFile.Template)
		}
		dynamicTemplates[dynamicFile.Template] = true
		if _, err := fs.Stat(
			assets.StaticFs,
			filepath.Join("template", rule.FileName, dynamicFile.Template),
		); err != nil {
			return fmt.Errorf("dynamicFiles.template %s 不存在: %w", dynamicFile.Template, err)
		}
		if _, err := template.New("path").Parse(dynamicFile.PathTemplate); err != nil {
			return fmt.Errorf("dynamicFiles.pathTemplate %s 无效: %w", dynamicFile.PathTemplate, err)
		}
	}

	for _, pathRule := range rule.Path {
		if pathRule.Source == "" {
			return fmt.Errorf("path.source 不能为空")
		}
		if pathRule.ValueKey == "" && pathRule.Target == "" && pathRule.WhenKey == "" {
			return fmt.Errorf("路径规则 %s 没有 target、valueKey 或条件", pathRule.Source)
		}
		if pathRule.WhenKey != "" && len(pathRule.WhenValues) == 0 {
			return fmt.Errorf("路径规则 %s 设置了 whenKey 但 whenValues 为空", pathRule.Source)
		}
	}
	return nil
}

func validateConditions(conditions []Condition) error {
	for _, condition := range conditions {
		if condition.Key == "" || len(condition.Equals) == 0 {
			return fmt.Errorf("key 和 equals 不能为空")
		}
	}
	return nil
}

func (r DefaultRules) GetAllRules() []RuleData {
	values := make([]RuleData, 0, len(r.ruleData))
	for _, value := range r.ruleData {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].Group == values[j].Group {
			return values[i].Name < values[j].Name
		}
		return values[i].Group < values[j].Group
	})
	return values
}

func (r DefaultRules) GetRules(name string) (RuleData, error) {
	if rule, exists := r.ruleData[name]; exists {
		return rule, nil
	}
	return RuleData{}, fmt.Errorf("规则 %s 不存在", name)
}

func (r *DefaultRules) AddRules(name string, rule RuleData) {
	r.ruleData[name] = rule
}
