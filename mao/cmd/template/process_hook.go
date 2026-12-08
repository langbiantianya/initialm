package template

import (
	"fmt"

	"mao/cmd/rules"
)

type processHookRequest struct {
	RuleFileName string         `json:"ruleFileName"`
	Values       map[string]any `json:"values"`
	Rule         rules.RuleData `json:"rule"`
}

type processHookResponse struct {
	Values map[string]any `json:"values"`
}

type processHookBridgeResponse struct {
	Values map[string]any `json:"values"`
	Error  string         `json:"error"`
}

type processHookRunner func(processHookRequest) (processHookResponse, error)

var processRuleHookRunner processHookRunner = platformProcessRuleHook

func applyProcessHook(request processHookRequest) (processHookResponse, error) {
	response, err := processRuleHookRunner(request)
	if err != nil {
		return response, err
	}
	if response.Values == nil {
		return response, fmt.Errorf("process Hook 返回了空字段对象")
	}
	return response, nil
}

func (t DefaultTemplate) processedData() (map[string]any, error) {
	response, err := applyProcessHook(processHookRequest{
		RuleFileName: t.rule.FileName,
		Values:       t.data,
		Rule:         t.rule,
	})
	if err != nil {
		return nil, fmt.Errorf("规则 %s 的 process Hook 执行失败: %w", t.rule.FileName, err)
	}
	return response.Values, nil
}
