(() => {
	const globalScope = globalThis;
	if (globalScope.__gendk_rule_runtime) {
		return;
	}

	const processModules = Object.create(null);
	const renderModules = Object.create(null);
	const ruleRuntimes = Object.create(null);

	function isFormValue(value) {
		return (
			typeof value === 'object' &&
			value !== null &&
			!Array.isArray(value) &&
			'type' in value &&
			'value' in value
		);
	}

	function unwrapValue(value) {
		return isFormValue(value) ? value.value : value;
	}

	function fieldText(value) {
		const unwrapped = unwrapValue(value);
		return unwrapped === null || unwrapped === undefined ? '' : String(unwrapped);
	}

	function decodeBase64Text(content) {
		const commaIndex = content.indexOf(',');
		const encoded = (
			content.startsWith('data:') && commaIndex >= 0 ? content.slice(commaIndex + 1) : content
		).replace(/\s/g, '');
		if (!encoded) {
			return '';
		}
		const binary = atob(encoded);
		const bytes = Uint8Array.from(binary, (character) => character.charCodeAt(0));
		return new TextDecoder('utf-8').decode(bytes);
	}

	function fieldContent(value) {
		if (isFormValue(value) && value.type === 'file') {
			return decodeBase64Text(fieldText(value));
		}
		return fieldText(value);
	}

	function escapeRegularExpression(value) {
		return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
	}

	function globMatches(filePath, pattern) {
		let expression = '^';
		for (let index = 0; index < pattern.length; index++) {
			const character = pattern[index];
			if (character === '*') {
				if (pattern[index + 1] === '*') {
					expression += '.*';
					index++;
				} else {
					expression += '[^/]*';
				}
			} else if (character === '?') {
				expression += '[^/]';
			} else {
				expression += escapeRegularExpression(character);
			}
		}
		return new RegExp(`${expression}$`).test(filePath);
	}

	function findFileHook(module, sourcePath) {
		if (!module) {
			return undefined;
		}
		if (typeof module[sourcePath] === 'function') {
			return module[sourcePath];
		}
		for (const [pattern, hook] of Object.entries(module)) {
			if (
				pattern !== 'renderFile' &&
				typeof hook === 'function' &&
				globMatches(sourcePath, pattern)
			) {
				return hook;
			}
		}
		return typeof module.renderFile === 'function' ? module.renderFile : undefined;
	}

	function normalizeResult(result, request) {
		if (result === undefined || result === null) {
			return { content: request.content, path: request.targetPath, skip: false };
		}
		if (typeof result === 'string') {
			return { content: result, path: request.targetPath, skip: false };
		}
		if (typeof result !== 'object' || Array.isArray(result)) {
			throw new Error('渲染文件钩子必须返回字符串、对象、null 或 undefined');
		}
		if ('then' in result && typeof result.then === 'function') {
			throw new Error('渲染文件钩子不支持异步 Promise');
		}
		if (result.content !== undefined && typeof result.content !== 'string') {
			throw new Error('渲染文件钩子的 content 必须是字符串');
		}
		if (result.path !== undefined && typeof result.path !== 'string') {
			throw new Error('渲染文件钩子的 path 必须是字符串');
		}
		if (result.skip !== undefined && typeof result.skip !== 'boolean') {
			throw new Error('渲染文件钩子的 skip 必须是布尔值');
		}
		return {
			content: result.content ?? request.content,
			path: result.path ?? request.targetPath,
			skip: result.skip ?? false
		};
	}

	function registerRuntime(ruleFileName, module) {
		if (!module || typeof module !== 'object' || Array.isArray(module)) {
			throw new Error(`规则 ${ruleFileName} 的 runtime 必须是对象`);
		}
		ruleRuntimes[ruleFileName] = module;
	}

	function getRuntime(ruleFileName) {
		const module = ruleRuntimes[ruleFileName];
		if (!module) {
			throw new Error(`规则 ${ruleFileName} 的 runtime.js 未加载`);
		}
		return module;
	}

	function registerProcess(ruleFileName, hook) {
		processModules[ruleFileName] = hook;
	}

	function registerRender(ruleFileName, hooks) {
		renderModules[ruleFileName] = hooks;
	}

	function runProcess(ruleFileName, requestJSON) {
		try {
			const request = JSON.parse(String(requestJSON));
			const hook = processModules[ruleFileName];
			const values = hook ? hook(request) : request.values;
			if (!values || typeof values !== 'object' || Array.isArray(values)) {
				throw new Error('process Hook 必须返回字段对象');
			}
			return JSON.stringify({ values });
		} catch (error) {
			return JSON.stringify({
				error: error instanceof Error ? error.message : String(error)
			});
		}
	}

	function runRender(ruleFileName, requestJSON) {
		try {
			const request = JSON.parse(String(requestJSON));
			const hook = findFileHook(renderModules[ruleFileName], request.sourcePath);
			if (!hook) {
				return JSON.stringify({
					content: request.content,
					path: request.targetPath,
					skip: false
				});
			}
			return JSON.stringify(normalizeResult(hook(request), request));
		} catch (error) {
			return JSON.stringify({
				error: error instanceof Error ? error.message : String(error)
			});
		}
	}

	globalScope.__gendk_rule_runtime = {
		registerRuntime,
		getRuntime,
		registerProcess,
		registerRender,
		runProcess,
		runRender,
		helpers: {
			fieldContent,
			fieldText
		}
	};
})();
