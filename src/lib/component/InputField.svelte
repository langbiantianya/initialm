<script>
	/**
	 * @type {{
	 *   data: any,
	 *   value?: string,
	 *   onchange?: (value: string) => void
	 * }}
	 */
	let { data, value = '', onchange = () => {} } = $props();
	const validator = $derived(data?.validate?.validatorExpr ?? data?.validate?.ValidatorExpr);
</script>

<label class="block w-full">
	<span class="mb-2 block text-sm font-semibold">{data.label}</span>
	<input
		name={data.key}
		type={data.type === 'password' ? 'password' : 'text'}
		class="input validator w-full"
		required={data?.validate?.required}
		placeholder={data?.tips}
		pattern={validator?.rule || undefined}
		autocomplete={data.type === 'password' ? 'new-password' : undefined}
		{value}
		oninput={(event) => onchange(event.currentTarget.value)}
	/>
	<span class="validator-hint">
		{data?.validate?.required && '必填。'}
		{validator?.message}
	</span>
</label>
