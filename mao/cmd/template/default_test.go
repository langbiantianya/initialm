package template

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"io"
	"mao/cmd/rules"
	"strings"
	"testing"
)

func generatedFiles(t *testing.T, data []byte) map[string]string {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("读取 ZIP 失败: %v", err)
	}
	files := make(map[string]string, len(reader.File))
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		opened, err := file.Open()
		if err != nil {
			t.Fatalf("打开 %s 失败: %v", file.Name, err)
		}
		content, err := io.ReadAll(opened)
		_ = opened.Close()
		if err != nil {
			t.Fatalf("读取 %s 失败: %v", file.Name, err)
		}
		files[file.Name] = string(content)
	}
	return files
}

func TestExampleTemplatesGenerateZip(t *testing.T) {
	fileValue := base64.StdEncoding.EncodeToString([]byte("uploaded by user"))
	cases := []struct {
		ruleName     string
		data         map[string]any
		expectedPath string
		expectedText string
	}{
		{
			ruleName: "数据上报模板1",
			data: map[string]any{
				"HelloText":     "DataSubmitDemo",
				"HelloFile":     fileValue,
				"HelloSelect":   "option-2",
				"HelloCheckbox": []string{"checkbox-1"},
			},
			expectedPath: "main.go",
			expectedText: "DataSubmitDemo",
		},
		{
			ruleName: "go web基础模板",
			data: map[string]any{
				"HelloText":     "GoWebDemo",
				"HelloFile":     fileValue,
				"HelloSelect":   "option-2",
				"HelloCheckbox": "checkbox-1,checkbox-2",
			},
			expectedPath: "main.go",
			expectedText: "GoWebDemo",
		},
		{
			ruleName: "java web基础模板",
			data: map[string]any{
				"HelloText": "JavaWebDemo",
			},
			expectedPath: "src/main/java/Hello.java",
			expectedText: "JavaWebDemo",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.ruleName, func(t *testing.T) {
			rule, err := rules.MaoRules.GetRules(testCase.ruleName)
			if err != nil {
				t.Fatalf("读取规则失败: %v", err)
			}
			renderer := NewTemplate(testCase.data, rule)
			zipData, err := renderer.GenZip()
			if err != nil {
				t.Fatalf("生成 ZIP 失败: %v", err)
			}
			files := generatedFiles(t, zipData)
			content, exists := files[testCase.expectedPath]
			if !exists {
				t.Fatalf("ZIP 缺少 %s，现有文件: %v", testCase.expectedPath, files)
			}
			if !strings.Contains(content, testCase.expectedText) {
				t.Fatalf("%s 未包含 %q: %s", testCase.expectedPath, testCase.expectedText, content)
			}

			fileName, err := renderer.FileName()
			if err != nil {
				t.Fatalf("生成下载文件名失败: %v", err)
			}
			if fileName != testCase.data["HelloText"].(string)+".zip" {
				t.Fatalf("下载文件名 = %q", fileName)
			}
		})
	}
}

func TestFileVariableReplacesPlaceholder(t *testing.T) {
	rule, err := rules.MaoRules.GetRules("go web基础模板")
	if err != nil {
		t.Fatal(err)
	}
	renderer := NewTemplate(map[string]any{
		"HelloText":     "GoWebDemo",
		"HelloFile":     base64.StdEncoding.EncodeToString([]byte("replacement")),
		"HelloSelect":   "option-2",
		"HelloCheckbox": "checkbox-1",
	}, rule)
	zipData, err := renderer.GenZip()
	if err != nil {
		t.Fatal(err)
	}
	files := generatedFiles(t, zipData)
	if files["go.mod"] == "" {
		t.Fatal("go.modd 未重命名为 go.mod")
	}
	if files["public/static/HelloFile.docx"] != "replacement" {
		t.Fatalf("上传文件未替换模板占位文件: %q", files["public/static/HelloFile.docx"])
	}
}
