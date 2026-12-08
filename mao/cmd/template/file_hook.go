package template

import (
	"fmt"

	"mao/cmd/rules"
)

type renderFileHookRequest struct {
	RuleFileName string         `json:"ruleFileName"`
	SourcePath   string         `json:"sourcePath"`
	TargetPath   string         `json:"targetPath"`
	Content      string         `json:"content"`
	Values       map[string]any `json:"values"`
	Rule         rules.RuleData `json:"rule"`
}

type renderFileHookResponse struct {
	Content string `json:"content"`
	Path    string `json:"path"`
	Skip    bool   `json:"skip"`
}
type renderFileHookBridgeResponse struct {
	Content *string `json:"content"`
	Path    *string `json:"path"`
	Skip    bool    `json:"skip"`
	Error   string  `json:"error"`
}

type renderFileHookRunner func(renderFileHookRequest) (renderFileHookResponse, error)

var fileHookRunner renderFileHookRunner = platformRenderFileHook

func defaultRenderFileHookResponse(request renderFileHookRequest) renderFileHookResponse {
	return renderFileHookResponse{
		Content: request.Content,
		Path:    request.TargetPath,
	}
}

func applyRenderFileHook(request renderFileHookRequest) (renderFileHookResponse, error) {
	response, err := fileHookRunner(request)
	if err != nil {
		return response, err
	}
	if response.Path == "" {
		response.Path = request.TargetPath
	}
	if response.Path == "" {
		return response, fmt.Errorf("JavaScript 文件钩子返回了空路径")
	}
	return response, nil
}
