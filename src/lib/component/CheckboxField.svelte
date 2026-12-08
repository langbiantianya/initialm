<script>
	import { availableOptions } from '$lib/form';

	/**
	 * @type {{
	 *   data: any,
	 *   values?: string[],
	 *   formValues?: Record<string, any>,
	 *   onchange?: (value: string[]) => void
	 * }}
	 */
	let { data, values = [], formValues = {}, onchange = () => {} } = $props();
	const options = $derived(availableOptions(data, formValues));

	/**
	 * @param {string} value
	 * @param {boolean} checked
	 */
	function toggle(value, checked) {
		const next = checked
			? values.includes(value)
				? values
				: [...values, value]
			: values.filter((item) => item !== value);
		onchange(next);
	}
</script>

<div class="w-full">
	<div class="mb-2 text-sm font-semibold">{data.label}</div>
	<div class="grid gap-2 sm:grid-cols-2">
		{#each options as option (option.value)}
			<label
				class="flex cursor-pointer items-center gap-2 rounded-lg border border-base-300 px-3 py-2 text-sm"
			>
				<input
					name={data.key}
					class="checkbox validator"
					type="checkbox"
					value={option.value}
					checked={values.includes(option.value)}
					placeholder={data.tips}
					onchange={(event) => toggle(option.value, event.currentTarget.checked)}
				/>
				<span>{option.label}</span>
			</label>
		{/each}
	</div>
</div>
