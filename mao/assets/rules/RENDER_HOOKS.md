# JavaScript 文件渲染钩子

可选文件 `mao/assets/rules/<规则文件名>.render.js` 由 Go 在逐文件渲染时调用。Go/WASM
直接读取内嵌的通用 `runtime.js`、同名的 `<规则文件名>.runtime.js` 和规则 Hook，
通过浏览器 JavaScript 引擎执行；
Svelte 页面不加载、注册或分发渲染 Hook。钩子在 Go `text/template` 展开后、写入 ZIP
前执行，只处理 `text` 和 `generated` 类型文件。

Hook 文件通过运行时注册函数匹配源文件路径，支持精确路径、`*` 和 `**`：

```js
(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('example');
	runtime.registerRender('example', {
		'build.gradle.kts': ({ content, values }) => ({
			content: ruleRuntime.renderGradleDependencies(content, values)
		}),
		'**/*.yaml': ({ content }) => ({ content, path: 'config/application.yaml' })
	});
})();
```

也可以注册 `renderFile` 作为兜底处理。钩子必须同步执行，可以返回新内容字符串或包含
`content`、`path`、`skip` 的对象。渲染 Hook 文件使用普通脚本格式，不使用 ES Module
的 `import`/`export` 语法。
