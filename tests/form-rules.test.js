import assert from 'node:assert/strict';
import test from 'node:test';

import {
	availableOptions,
	componentVisible,
	defaultFormValues,
	normalizeSelectValues
} from '../src/lib/form.js';

const components = [
	{
		label: '提供商',
		type: 'select',
		key: 'provider',
		options: [
			{ label: '本地', value: 'local', default: true },
			{ label: '云端', value: 'cloud' }
		]
	},
	{
		label: '协议',
		type: 'select',
		key: 'protocol',
		options: [
			{
				label: 'OIDC',
				value: 'oidc',
				default: true,
				when: [{ key: 'provider', equals: ['cloud'] }]
			},
			{
				label: 'OAuth',
				value: 'oauth',
				when: [{ key: 'provider', equals: ['local'] }]
			}
		]
	},
	{
		label: '客户端密钥',
		type: 'text',
		key: 'clientSecret',
		when: [{ key: 'provider', equals: ['cloud'] }]
	}
];

test('表单默认值按组件顺序和条件选项初始化', () => {
	const values = defaultFormValues({ data: { components } });
	assert.deepEqual(values, {
		provider: 'local',
		protocol: 'oauth',
		clientSecret: ''
	});
});

test('条件组件与条件选项使用当前表单值计算', () => {
	const values = { provider: 'cloud' };
	assert.equal(componentVisible(components[2], values), true);
	assert.deepEqual(
		availableOptions(components[1], values).map((option) => option.value),
		['oidc']
	);
});

test('上游选择变化后自动切换到当前可用的默认选项', () => {
	const values = { provider: 'local', protocol: 'oidc' };
	normalizeSelectValues(components, values);
	assert.equal(values.protocol, 'oauth');
});
