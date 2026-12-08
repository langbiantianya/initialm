import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

import Go from '../src/lib/wsam/wasm_exec.js';

const root = fileURLToPath(new URL('..', import.meta.url));
const outputDirectory = '/tmp/initialm-template-validation';
const wasmPath = new URL('../static/wasm/app.wasm', import.meta.url);

async function waitForGlobal(name) {
	for (let attempt = 0; attempt < 100; attempt++) {
		if (typeof globalThis[name] === 'function') {
			return;
		}
		await new Promise((resolve) => setTimeout(resolve, 10));
	}
	throw new Error(`WASM 未注册全局函数 ${name}`);
}

function text(value) {
	return { type: 'text', value };
}

function extractZip(zipPath, filePath) {
	const result = spawnSync('unzip', ['-p', zipPath, filePath], {
		encoding: 'utf8'
	});
	assert.equal(result.status, 0, result.stderr);
	return result.stdout;
}

rmSync(outputDirectory, { recursive: true, force: true });
mkdirSync(outputDirectory, { recursive: true });

const go = new Go();
const wasm = readFileSync(wasmPath);
const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
void go.run(instance);
await waitForGlobal('genZip');

const fileValue = Buffer.from('用户上传内容').toString('base64');
const cases = [
	{
		id: 'data_submit',
		name: '数据上报模板1',
		values: {
			HelloText: 'DataSubmitDemo',
			HelloFile: fileValue,
			HelloSelect: 'option-2',
			HelloCheckbox: ['checkbox-1']
		},
		fileName: 'DataSubmitDemo.zip',
		files: ['go.mod', 'main.go', 'public/static/HelloFile.docx'],
		checks: [
			['main.go', /数据上报示例: DataSubmitDemo/],
			['public/static/HelloFile.docx', /用户上传内容/]
		]
	},
	{
		id: 'go_web',
		name: 'go web基础模板',
		values: {
			HelloText: 'GoWebDemo',
			HelloFile: fileValue,
			HelloSelect: 'option-2',
			HelloCheckbox: ['checkbox-1', 'checkbox-2']
		},
		fileName: 'GoWebDemo.zip',
		files: ['go.mod', 'main.go', 'public/static/HelloFile.docx'],
		checks: [
			['main.go', /多选: checkbox-1,checkbox-2/],
			['main.go', /渲染 Hook 已执行: option-2/],
			['public/static/HelloFile.docx', /用户上传内容/]
		]
	},
	{
		id: 'java_web',
		name: 'java web基础模板',
		values: {
			HelloText: 'JavaWebDemo'
		},
		fileName: 'JavaWebDemo.zip',
		files: ['src/main/java/Hello.java'],
		checks: [['src/main/java/Hello.java', /Java Web 示例: JavaWebDemo/]]
	}
];

for (const testCase of cases) {
	const request = {
		name: testCase.name,
		data: Object.fromEntries(
			Object.entries(testCase.values).map(([key, value]) => [
				key,
				Array.isArray(value)
					? text(value)
					: key === 'HelloFile'
						? { type: 'file', value }
						: text(value)
			])
		)
	};
	const result = JSON.parse(globalThis.genZip(JSON.stringify(request)));
	assert.equal(result.error, undefined, result.error);
	assert.equal(result.fileName, testCase.fileName);

	const zipPath = join(outputDirectory, `${testCase.id}.zip`);
	writeFileSync(zipPath, Buffer.from(result.data, 'base64'));
	const list = spawnSync('unzip', ['-Z1', zipPath], { encoding: 'utf8' });
	assert.equal(list.status, 0, list.stderr);
	const entries = list.stdout.trim().split('\n');
	for (const filePath of testCase.files) {
		assert.ok(entries.includes(filePath), `${testCase.id} 缺少 ${filePath}`);
	}
	for (const [filePath, pattern] of testCase.checks) {
		assert.match(extractZip(zipPath, filePath), pattern);
	}
}

assert.ok(existsSync(root));
console.log(`已验证 ${cases.length} 个示例模板，压缩包位于 ${outputDirectory}`);
