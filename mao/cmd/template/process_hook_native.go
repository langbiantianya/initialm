//go:build !js

package template

func platformProcessRuleHook(request processHookRequest) (processHookResponse, error) {
	return processHookResponse{Values: request.Values}, nil
}
