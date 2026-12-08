(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('go_web');
	runtime.registerProcess('go_web', ({ values }) => ruleRuntime.processValues(values));
})();
