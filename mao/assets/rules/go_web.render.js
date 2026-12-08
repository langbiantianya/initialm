(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('go_web');
	runtime.registerRender('go_web', {
		'main.go': ({ content, values }) => ({
			content: ruleRuntime.renderMain(content, values)
		})
	});
})();
