//go:build !js

package template

func platformRenderFileHook(request renderFileHookRequest) (renderFileHookResponse, error) {
	return defaultRenderFileHookResponse(request), nil
}
