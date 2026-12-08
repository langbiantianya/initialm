//go:build js && wasm

package template

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

func platformProcessRuleHook(request processHookRequest) (processHookResponse, error) {
	if err := ensureHookRuntime(); err != nil {
		return processHookResponse{}, err
	}
	if err := ensureRuleScript(request.RuleFileName, ".process.js", loadedProcessRules); err != nil {
		return processHookResponse{}, err
	}
	runtime := js.Global().Get("__gendk_rule_runtime")
	run := runtime.Get("runProcess")
	if run.Type() != js.TypeFunction {
		return processHookResponse{}, fmt.Errorf("Hook 运行时没有 runProcess 函数")
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return processHookResponse{}, fmt.Errorf("序列化 process Hook 请求失败: %w", err)
	}
	result := run.Invoke(request.RuleFileName, string(encoded))
	if result.Type() != js.TypeString {
		return processHookResponse{}, fmt.Errorf("process Hook 必须返回 JSON 字符串")
	}
	var response processHookBridgeResponse
	if err := json.Unmarshal([]byte(result.String()), &response); err != nil {
		return processHookResponse{}, fmt.Errorf("解析 process Hook 结果失败: %w", err)
	}
	if response.Error != "" {
		return processHookResponse{}, fmt.Errorf("%s", response.Error)
	}
	return processHookResponse{Values: response.Values}, nil
}
