<script>
	import { availableOptions } from '$lib/form';

	/**
	 * @type {{
	 *   data: any,
	 *   value?: string,
	 *   formValues?: Record<string, any>,
	 *   onchange?: (value: string) => void
	 * }}
	 */
	let { data, value = '', formValues = {}, onchange = () => {} } = $props();
	const options = $derived(availableOptions(data, formValues));
</script>

<label class="block w-full">
	<span class="mb-2 block text-sm font-semibold">{data.label}</span>
	<select
		name={data.key}
		class="select validator w-full"
		required={data?.validate?.required}
		{value}
		onchange={(event) => onchange(event.currentTarget.value)}
	>
		{#each options as option (option.value)}
			<option value={option.value}>
				{option.label}
			</option>
		{/each}
	</select>
	<span class="validator-hint">{data?.validate?.required && '必填'}</span>
</label>
