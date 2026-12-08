package rules

import "testing"

func TestInitialmExampleRulesLoaded(t *testing.T) {
	cases := []struct {
		name     string
		fileName string
		group    string
	}{
		{name: "数据上报模板1", fileName: "data_submit", group: "数据上报"},
		{name: "go web基础模板", fileName: "go_web", group: "web 模板"},
		{name: "java web基础模板", fileName: "java_web", group: "web 模板"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rule, err := MaoRules.GetRules(testCase.name)
			if err != nil {
				t.Fatalf("读取规则失败: %v", err)
			}
			if rule.FileName != testCase.fileName {
				t.Fatalf("规则文件名 = %q, 期望 %q", rule.FileName, testCase.fileName)
			}
			if rule.Group != testCase.group {
				t.Fatalf("分组 = %q, 期望 %q", rule.Group, testCase.group)
			}
			if rule.Version != 1 {
				t.Fatalf("版本 = %d, 期望 1", rule.Version)
			}
			if len(rule.Components) == 0 {
				t.Fatal("组件不能为空")
			}
		})
	}
}

func TestValidateRuleDataRejectsIncompleteRule(t *testing.T) {
	err := validateRuleData(RuleData{Version: 1, FileName: "invalid"})
	if err == nil {
		t.Fatal("不完整规则应当校验失败")
	}
}
