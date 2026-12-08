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
	<textarea
		name={data.key}
		class="textarea validator min-h-28 w-full"
		required={data?.validate?.required}
		placeholder={data?.tips}
		{value}
		oninput={(event) => onchange(event.currentTarget.value)}
	></textarea>
	<span class="validator-hint">{validator?.message}</span>
</label>
