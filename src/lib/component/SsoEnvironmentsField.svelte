<script>
	/**
	 * @type {{
	 *   data: any,
	 *   value?: string,
	 *   onchange?: (value: string) => void
	 * }}
	 */
	let { data, value = '', onchange = () => {} } = $props();

	const providerOptions = [
		{ label: 'Microsoft Entra ID', value: 'microsoft' },
		{ label: 'Okta', value: 'okta' },
		{ label: 'Google', value: 'google' },
		{ label: '企业微信', value: 'wecom' },
		{ label: '飞书', value: 'feishu' },
		{ label: 'QQ', value: 'qq' },
		{ label: '微信开放平台', value: 'wechat' }
	];

	/** @type {Record<string, string>} */
	const protocolLabels = {
		oidc: 'OIDC',
		saml2: 'SAML 2.0',
		oauth2: 'OAuth 2.0'
	};

	/**
	 * @param {string | undefined} provider
	 */
	function protocolsFor(provider) {
		if (provider === 'microsoft' || provider === 'okta') {
			return ['oidc', 'saml2'];
		}
		if (provider === 'google') {
			return ['oidc'];
		}
		return ['oauth2'];
	}

	function createEnvironment(index = 0, name = index === 0 ? 'local' : `env${index + 1}`) {
		return {
			name,
			provider: 'microsoft',
			protocol: 'oidc',
			publicBaseURL: '',
			sendMetrics: index === 0 ? 'false' : 'true',
			microsoftTenantID: '',
			microsoftClientID: '',
			microsoftClientSecret: '',
			microsoftSAMLSSOURL: '',
			microsoftSAMLIDPEntityID: '',
			oktaOrgURL: '',
			oktaOIDCBaseURL: '',
			oktaClientID: '',
			oktaClientSecret: '',
			oktaSAMLSSOURL: '',
			oktaSAMLIDPEntityID: '',
			googleClientID: '',
			googleClientSecret: '',
			wecomCorpID: '',
			wecomAgentID: '',
			wecomCorpSecret: '',
			wecomAuthorizationMode: 'web',
			feishuAppID: '',
			feishuAppSecret: '',
			feishuUsernameAttribute: 'user_id',
			qqAppID: '',
			qqAppKey: '',
			qqUsernameAttribute: 'openid',
			wechatAppID: '',
			wechatAppSecret: '',
			wechatUsernameAttribute: 'openid',
			ssoEntityID: '',
			ssoAudience: '',
			samlCertificate: '',
			samlDecryptEncryptedAssertion: 'false',
			samlDecryptionPrivateKey: ''
		};
	}

	/**
	 * @param {string} serialized
	 */
	function initialEnvironments(serialized) {
		try {
			const parsed = JSON.parse(serialized);
			if (Array.isArray(parsed) && parsed.length > 0) {
				return parsed;
			}
		} catch {
			// 使用默认环境
		}
		return [createEnvironment()];
	}

	let environments = $state(initialEnvironments(value));
	let serializedEnvironments = $derived(JSON.stringify(environments));
	let lastSerializedEnvironments = '';
	let duplicateNames = $derived(
		environments.some((environment, index) => {
			const name = environment.name.trim().toLowerCase();
			return (
				name !== '' &&
				environments.findIndex((candidate) => candidate.name.trim().toLowerCase() === name) !==
					index
			);
		})
	);
	$effect(() => {
		if (serializedEnvironments !== lastSerializedEnvironments) {
			lastSerializedEnvironments = serializedEnvironments;
			onchange(serializedEnvironments);
		}
	});

	/**
	 * @param {ReturnType<typeof createEnvironment>} environment
	 * @param {string} provider
	 */
	function updateProvider(environment, provider) {
		environment.provider = provider;
		environment.protocol = protocolsFor(provider)[0];
	}

	function addEnvironment() {
		const names = new Set(environments.map((environment) => environment.name.trim().toLowerCase()));
		let suffix = environments.length + 1;
		while (names.has(`env${suffix}`)) {
			suffix++;
		}
		environments.push(createEnvironment(environments.length, `env${suffix}`));
	}

	/**
	 * @param {number} index
	 */
	function removeEnvironment(index) {
		if (environments.length > 1) {
			environments.splice(index, 1);
		}
	}
</script>

<div class="space-y-4">
	<div>
		<span class="block text-sm font-semibold">{data.label}</span>
		{#if data.tips}
			<span class="mt-1 block text-xs opacity-70">{data.tips}</span>
		{/if}
	</div>

	{#if duplicateNames}
		<div class="alert alert-error py-2 text-sm">环境名称不能重复</div>
	{/if}

	{#each environments as environment, index (environment)}
		<section class="rounded-xl border border-base-300 p-4">
			<div class="mb-4 flex items-center justify-between gap-3">
				<strong>环境 {index + 1}</strong>
				<button
					class="btn btn-ghost btn-xs"
					type="button"
					disabled={environments.length === 1}
					onclick={() => removeEnvironment(index)}
				>
					删除
				</button>
			</div>

			<div class="grid gap-4">
				<label class="block">
					<span class="mb-2 block text-sm font-semibold">环境名称</span>
					<input
						class="input validator w-full"
						bind:value={environment.name}
						required
						pattern="[A-Za-z0-9][A-Za-z0-9_.-]*"
						placeholder="local、poc、prod"
					/>
					<span class="validator-hint">用于生成 application-&lt;环境名&gt;.yml</span>
				</label>

				<div class="grid gap-4 sm:grid-cols-2">
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">IdP 提供商</span>
						<select
							class="select w-full"
							value={environment.provider}
							onchange={(event) => updateProvider(environment, event.currentTarget.value)}
						>
							{#each providerOptions as provider (provider.value)}
								<option value={provider.value}>{provider.label}</option>
							{/each}
						</select>
					</label>

					<label class="block">
						<span class="mb-2 block text-sm font-semibold">接入方式</span>
						<select class="select w-full" bind:value={environment.protocol}>
							{#each protocolsFor(environment.provider) as protocol (protocol)}
								<option value={protocol}>{protocolLabels[protocol]}</option>
							{/each}
						</select>
					</label>
				</div>

				<label class="block">
					<span class="mb-2 block text-sm font-semibold">SSO 服务公网地址</span>
					<input
						class="input validator w-full"
						type="url"
						bind:value={environment.publicBaseURL}
						required
						placeholder="https://sso.example.com"
					/>
				</label>

				<label class="block">
					<span class="mb-2 block text-sm font-semibold">上报 Prometheus 指标</span>
					<select class="select w-full" bind:value={environment.sendMetrics}>
						<option value="true">是</option>
						<option value="false">否</option>
					</select>
				</label>

				{#if environment.provider === 'microsoft'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">Microsoft Tenant ID</span>
						<input class="input w-full" bind:value={environment.microsoftTenantID} required />
					</label>
					{#if environment.protocol === 'oidc'}
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Microsoft Client ID</span>
							<input class="input w-full" bind:value={environment.microsoftClientID} required />
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Microsoft Client Secret</span>
							<input
								class="input w-full"
								type="password"
								bind:value={environment.microsoftClientSecret}
								required
							/>
						</label>
					{:else}
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Microsoft SAML SSO URL</span>
							<input
								class="input w-full"
								type="url"
								bind:value={environment.microsoftSAMLSSOURL}
								placeholder="留空时根据 Tenant ID 自动生成"
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Microsoft IdP Entity ID</span>
							<input
								class="input w-full"
								bind:value={environment.microsoftSAMLIDPEntityID}
								placeholder="留空时根据 Tenant ID 自动生成"
							/>
						</label>
					{/if}
				{:else if environment.provider === 'okta'}
					{#if environment.protocol === 'oidc'}
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta 组织地址</span>
							<input
								class="input w-full"
								type="url"
								bind:value={environment.oktaOrgURL}
								required
								placeholder="https://example.okta.com"
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta OIDC Base URL</span>
							<input
								class="input w-full"
								bind:value={environment.oktaOIDCBaseURL}
								placeholder="留空时使用 /oauth2/default/v1"
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta Client ID</span>
							<input class="input w-full" bind:value={environment.oktaClientID} required />
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta Client Secret</span>
							<input
								class="input w-full"
								type="password"
								bind:value={environment.oktaClientSecret}
								required
							/>
						</label>
					{:else}
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta SAML SSO URL</span>
							<input
								class="input w-full"
								type="url"
								bind:value={environment.oktaSAMLSSOURL}
								required
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">Okta IdP Entity ID</span>
							<input class="input w-full" bind:value={environment.oktaSAMLIDPEntityID} required />
						</label>
					{/if}
				{:else if environment.provider === 'google'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">Google Client ID</span>
						<input class="input w-full" bind:value={environment.googleClientID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">Google Client Secret</span>
						<input
							class="input w-full"
							type="password"
							bind:value={environment.googleClientSecret}
							required
						/>
					</label>
				{:else if environment.provider === 'wecom'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">企业微信 Corp ID</span>
						<input class="input w-full" bind:value={environment.wecomCorpID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">企业微信 Agent ID</span>
						<input class="input w-full" bind:value={environment.wecomAgentID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">企业微信 Corp Secret</span>
						<input
							class="input w-full"
							type="password"
							bind:value={environment.wecomCorpSecret}
							required
						/>
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">企业微信授权模式</span>
						<select class="select w-full" bind:value={environment.wecomAuthorizationMode}>
							<option value="web">网页授权</option>
							<option value="qr">桌面扫码</option>
						</select>
					</label>
				{:else if environment.provider === 'feishu'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">飞书 App ID</span>
						<input class="input w-full" bind:value={environment.feishuAppID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">飞书 App Secret</span>
						<input
							class="input w-full"
							type="password"
							bind:value={environment.feishuAppSecret}
							required
						/>
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">飞书用户名映射字段</span>
						<select class="select w-full" bind:value={environment.feishuUsernameAttribute}>
							<option value="user_id">User ID</option>
							<option value="enterprise_email">企业邮箱</option>
							<option value="email">个人邮箱</option>
							<option value="employee_no">工号</option>
							<option value="open_id">Open ID</option>
							<option value="union_id">Union ID</option>
							<option value="mobile">手机号</option>
							<option value="name">姓名</option>
							<option value="en_name">英文名</option>
						</select>
					</label>
				{:else if environment.provider === 'qq'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">QQ App ID</span>
						<input class="input w-full" bind:value={environment.qqAppID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">QQ App Key</span>
						<input
							class="input w-full"
							type="password"
							bind:value={environment.qqAppKey}
							required
						/>
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">QQ 用户名映射字段</span>
						<select class="select w-full" bind:value={environment.qqUsernameAttribute}>
							<option value="openid">OpenID</option>
							<option value="nickname">昵称</option>
						</select>
					</label>
				{:else if environment.provider === 'wechat'}
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">微信 App ID</span>
						<input class="input w-full" bind:value={environment.wechatAppID} required />
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">微信 App Secret</span>
						<input
							class="input w-full"
							type="password"
							bind:value={environment.wechatAppSecret}
							required
						/>
					</label>
					<label class="block">
						<span class="mb-2 block text-sm font-semibold">微信用户名映射字段</span>
						<select class="select w-full" bind:value={environment.wechatUsernameAttribute}>
							<option value="openid">OpenID</option>
							<option value="unionid">UnionID</option>
							<option value="nickname">昵称</option>
						</select>
					</label>
				{/if}

				{#if environment.protocol === 'saml2'}
					<div class="grid gap-4 rounded-lg bg-base-200/60 p-3">
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">SP Entity ID</span>
							<input
								class="input w-full"
								bind:value={environment.ssoEntityID}
								placeholder="留空时使用 SSO 回调地址"
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">SAML Audience</span>
							<input
								class="input w-full"
								bind:value={environment.ssoAudience}
								placeholder="留空时使用 SP Entity ID"
							/>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">SAML 签名证书</span>
							<textarea
								class="textarea min-h-32 w-full font-mono text-xs"
								bind:value={environment.samlCertificate}
								required
							></textarea>
						</label>
						<label class="block">
							<span class="mb-2 block text-sm font-semibold">启用 SAML 加密断言</span>
							<select class="select w-full" bind:value={environment.samlDecryptEncryptedAssertion}>
								<option value="false">否</option>
								<option value="true">是</option>
							</select>
						</label>
						{#if environment.samlDecryptEncryptedAssertion === 'true'}
							<label class="block">
								<span class="mb-2 block text-sm font-semibold">SAML 解密私钥</span>
								<textarea
									class="textarea min-h-32 w-full font-mono text-xs"
									bind:value={environment.samlDecryptionPrivateKey}
									required
								></textarea>
							</label>
						{/if}
					</div>
				{/if}
			</div>
		</section>
	{/each}

	<button class="btn btn-outline w-full" type="button" onclick={addEnvironment}> 添加环境 </button>
</div>
