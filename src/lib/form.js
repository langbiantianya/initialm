/**
 * @typedef {{ key: string, equals: string[] }} Condition
 * @typedef {{ label: string, value: string, default?: boolean, when?: Condition[] }} Option
 * @typedef {{
 *   label: string,
 *   key: string,
 *   type: string,
 *   tips?: string,
 *   when?: Condition[],
 *   options?: Option[],
 *   validate?: any
 * }} Component
 */

/**
 * @param {Condition[] | undefined} conditions
 * @param {Record<string, any>} values
 */
export function conditionsMatch(conditions, values) {
	return (
		!conditions?.length ||
		conditions.every((condition) =>
			(condition.equals ?? []).includes(String(values[condition.key] ?? ''))
		)
	);
}

/**
 * @param {Component} component
 * @param {Record<string, any>} values
 */
export function componentVisible(component, values) {
	return conditionsMatch(component.when, values);
}

/**
 * @param {Component} component
 * @param {Record<string, any>} values
 * @returns {Option[]}
 */
export function availableOptions(component, values) {
	return (component.options ?? []).filter((option) => conditionsMatch(option.when, values));
}

/**
 * @param {{ data?: { components?: Component[] } } | undefined} rule
 */
export function defaultFormValues(rule) {
	/** @type {Record<string, any>} */
	const values = {};
	for (const component of rule?.data?.components ?? []) {
		if (component.type === 'select') {
			const options = availableOptions(component, values);
			values[component.key] =
				options.find((option) => option.default)?.value ?? options[0]?.value ?? '';
		} else if (component.type === 'checkbox') {
			values[component.key] = availableOptions(component, values)
				.filter((option) => option.default)
				.map((option) => option.value);
		} else if (component.type !== 'file') {
			values[component.key] = '';
		}
	}
	return values;
}

/**
 * 当上游选择变化时，确保所有下拉框仍持有当前可见的合法选项。
 * @param {Component[]} components
 * @param {Record<string, any>} values
 */
export function normalizeSelectValues(components, values) {
	for (const component of components) {
		if (component.type !== 'select') {
			continue;
		}
		const options = availableOptions(component, values);
		if (!options.some((option) => option.value === values[component.key])) {
			values[component.key] =
				options.find((option) => option.default)?.value ?? options[0]?.value ?? '';
		}
	}
}
