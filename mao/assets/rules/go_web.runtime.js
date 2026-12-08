(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const fieldText = runtime.helpers.fieldText;

	function processValues(values) {
		return {
			...values,
			HelloCheckbox: Array.isArray(values.HelloCheckbox)
				? values.HelloCheckbox.join(',')
				: fieldText(values.HelloCheckbox)
		};
	}

	function renderMain(content, values) {
		return content.replace(
			'// __GENDK_RENDER_HOOK__',
			`// 渲染 Hook 已执行: ${fieldText(values.HelloSelect)}`
		);
	}

	runtime.registerRuntime('go_web', { processValues, renderMain });
})();
