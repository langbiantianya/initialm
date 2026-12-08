//go:build js && wasm

package template

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

func platformRenderFileHook(request renderFileHookRequest) (renderFileHookResponse, error) {
	if err := ensureHookRuntime(); err != nil {
		return renderFileHookResponse{}, err
	}
	if err := ensureRuleScript(request.RuleFileName, ".render.js", loadedRenderRules); err != nil {
		return renderFileHookResponse{}, err
	}
	runtime := js.Global().Get("__gendk_rule_runtime")
	run := runtime.Get("runRender")
	if run.Type() != js.TypeFunction {
		return renderFileHookResponse{}, fmt.Errorf("渲染 Hook 运行时没有 run 函数")
	}

	encoded, err := json.Marshal(request)
	if err != nil {
		return renderFileHookResponse{}, fmt.Errorf("序列化文件钩子请求失败: %w", err)
	}
	result := run.Invoke(request.RuleFileName, string(encoded))
	if result.Type() != js.TypeString {
		return renderFileHookResponse{}, fmt.Errorf("JavaScript 文件钩子必须返回 JSON 字符串")
	}

	var response renderFileHookBridgeResponse
	if err := json.Unmarshal([]byte(result.String()), &response); err != nil {
		return renderFileHookResponse{}, fmt.Errorf("解析文件钩子结果失败: %w", err)
	}
	if response.Error != "" {
		return renderFileHookResponse{}, fmt.Errorf("%s", response.Error)
	}
	resultResponse := defaultRenderFileHookResponse(request)
	if response.Content != nil {
		resultResponse.Content = *response.Content
	}
	if response.Path != nil {
		resultResponse.Path = *response.Path
	}
	resultResponse.Skip = response.Skip
	return resultResponse, nil
}
