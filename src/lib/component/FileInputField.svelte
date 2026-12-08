<script>
	let { data } = $props();
</script>

<label class="block w-full">
	<span class="mb-2 block text-sm font-semibold">{data.label}</span>
	<input
		name={data.key}
		type="file"
		class="file-input validator w-full"
		required={data?.validate?.required}
		placeholder={data.tips}
	/>
	<span class="validator-hint">{data?.validate?.required && '必填'}</span>
</label>
