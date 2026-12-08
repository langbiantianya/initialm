# Go 表单值处理 Hook

可选文件 `mao/assets/rules/<规则文件名>.process.js` 由 Go 在开始渲染前调用，用于生成
多个文件共用的最终字段。Svelte 只负责表单交互和原始值收集，不执行这些逻辑。
规则业务逻辑放在同名的 `mao/assets/rules/<规则文件名>.runtime.js`，Go 会先加载该文件。

```js
(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('example');
	runtime.registerProcess('example', ({ values }) => ruleRuntime.processValues(values));
})();
```

只影响单个业务文件的内容使用 `<规则文件名>.render.js`，详见 `RENDER_HOOKS.md`。
详细约定见仓库根目录的 `Rules.md`。
