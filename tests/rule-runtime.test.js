import assert from 'node:assert/strict';
import test from 'node:test';

await import('../mao/assets/rules/runtime.js');
await import('../mao/assets/rules/go_web.runtime.js');
await import('../mao/assets/rules/go_web.process.js');
await import('../mao/assets/rules/go_web.render.js');

const runtime = globalThis.__gendk_rule_runtime;

function runProcess(values) {
	return JSON.parse(
		runtime.runProcess('go_web', JSON.stringify({ ruleFileName: 'go_web', values, rule: {} }))
	);
}

function runRender(request) {
	return JSON.parse(runtime.runRender('go_web', JSON.stringify(request)));
}

test('process Hook 将多选字段转换为共用文本字段', () => {
	const result = runProcess({
		HelloText: 'demo',
		HelloSelect: 'option-2',
		HelloCheckbox: ['checkbox-1', 'checkbox-2']
	});
	assert.equal(result.error, undefined);
	assert.equal(result.values.HelloCheckbox, 'checkbox-1,checkbox-2');
});

test('render Hook 按文件路径修改模板展开后的内容', () => {
	const result = runRender({
		ruleFileName: 'go_web',
		sourcePath: 'main.go',
		targetPath: 'main.go',
		content: 'package main\n// __GENDK_RENDER_HOOK__\n',
		values: { HelloSelect: 'option-2' },
		rule: {}
	});
	assert.equal(result.error, undefined);
	assert.equal(result.content, 'package main\n// 渲染 Hook 已执行: option-2\n');
	assert.equal(result.path, 'main.go');
	assert.equal(result.skip, false);
});

test('没有匹配的 render Hook 时保持文件不变', () => {
	const result = runRender({
		ruleFileName: 'go_web',
		sourcePath: 'README.md',
		targetPath: 'README.md',
		content: '# demo',
		values: {},
		rule: {}
	});
	assert.deepEqual(result, {
		content: '# demo',
		path: 'README.md',
		skip: false
	});
});

test('render Hook 拒绝异步 Promise', () => {
	runtime.registerRender('async-example', {
		'**/*.md': async () => ({ content: 'async' })
	});
	const result = JSON.parse(
		runtime.runRender(
			'async-example',
			JSON.stringify({
				sourcePath: 'docs/README.md',
				targetPath: 'docs/README.md',
				content: '',
				values: {},
				rule: {}
			})
		)
	);
	assert.match(result.error, /不支持异步 Promise/);
});
