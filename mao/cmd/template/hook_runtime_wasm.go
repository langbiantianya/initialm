//go:build js && wasm

package template

import (
	"errors"
	"fmt"
	"io/fs"
	"mao/assets"
	"sync"
	"syscall/js"
)

var hookRuntimeOnce sync.Once
var hookRuntimeErr error
var loadedRuntimeRules = make(map[string]bool)
var loadedProcessRules = make(map[string]bool)
var loadedRenderRules = make(map[string]bool)

func evalJavaScript(source string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("执行 JavaScript 失败: %v", recovered)
		}
	}()
	js.Global().Get("eval").Invoke(source)
	return nil
}

func ensureHookRuntime() error {
	hookRuntimeOnce.Do(func() {
		source, err := assets.StaticFs.ReadFile("rules/runtime.js")
		if err != nil {
			hookRuntimeErr = fmt.Errorf("读取 Hook 运行时失败: %w", err)
			return
		}
		hookRuntimeErr = evalJavaScript(string(source))
	})
	return hookRuntimeErr
}

func ensureRuleScript(ruleFileName, suffix string, loaded map[string]bool) error {
	if loaded[ruleFileName] {
		return nil
	}
	if suffix != ".runtime.js" {
		if err := ensureRuleScript(ruleFileName, ".runtime.js", loadedRuntimeRules); err != nil {
			return err
		}
	}
	fileName := "rules/" + ruleFileName + suffix
	source, err := assets.StaticFs.ReadFile(fileName)
	if errors.Is(err, fs.ErrNotExist) {
		loaded[ruleFileName] = true
		return nil
	}
	if err != nil {
		return fmt.Errorf("读取规则 %s 的 %s Hook 失败: %w", ruleFileName, suffix, err)
	}
	if err := evalJavaScript(string(source)); err != nil {
		return fmt.Errorf("加载规则 %s 的 %s Hook 失败: %w", ruleFileName, suffix, err)
	}
	loaded[ruleFileName] = true
	return nil
}
