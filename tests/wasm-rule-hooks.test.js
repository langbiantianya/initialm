import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import test from 'node:test';

import Go from '../src/lib/wsam/wasm_exec.js';

async function waitForGlobal(name) {
	for (let attempt = 0; attempt < 100; attempt++) {
		if (typeof globalThis[name] === 'function') {
			return;
		}
		await new Promise((resolve) => setTimeout(resolve, 10));
	}
	throw new Error(`WASM 未注册全局函数 ${name}`);
}

test('Go/WASM 在渲染时自行加载 process 与 render Hook', async () => {
	assert.equal(globalThis.__gendk_rule_runtime, undefined);

	const go = new Go();
	const wasm = await readFile(new URL('../static/wasm/app.wasm', import.meta.url));
	const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
	void go.run(instance);
	await waitForGlobal('genZip');

	const request = {
		name: 'go web基础模板',
		data: {
			HelloText: { type: 'text', value: 'WasmHookDemo' },
			HelloFile: { type: 'file', value: Buffer.from('uploaded file').toString('base64') },
			HelloSelect: { type: 'text', value: 'option-2' },
			HelloCheckbox: { type: 'text', value: ['checkbox-1', 'checkbox-2'] }
		}
	};
	const result = JSON.parse(globalThis.genZip(JSON.stringify(request)));
	assert.equal(result.error, undefined);
	assert.equal(result.fileName, 'WasmHookDemo.zip');
	assert.equal(typeof result.data, 'string');

	const runtime = globalThis.__gendk_rule_runtime;
	assert.equal(typeof runtime?.runProcess, 'function');
	assert.equal(typeof runtime?.runRender, 'function');

	const processed = JSON.parse(
		runtime.runProcess(
			'go_web',
			JSON.stringify({
				values: {
					HelloText: 'demo',
					HelloCheckbox: ['checkbox-1', 'checkbox-2']
				},
				rule: {}
			})
		)
	);
	assert.equal(processed.values.HelloCheckbox, 'checkbox-1,checkbox-2');

	const hookResult = JSON.parse(
		runtime.runRender(
			'go_web',
			JSON.stringify({
				sourcePath: 'main.go',
				targetPath: 'main.go',
				content: '// __GENDK_RENDER_HOOK__',
				values: { HelloSelect: 'option-2' },
				rule: {}
			})
		)
	);
	assert.equal(hookResult.content, '// 渲染 Hook 已执行: option-2');
});
