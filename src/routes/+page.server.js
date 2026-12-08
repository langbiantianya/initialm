/** @type {Record<string, { default: any }>} */
const jsonImports = import.meta.glob('/mao/assets/rules/*.json', { eager: true });

export async function load() {
	const rulesData = Object.entries(jsonImports)
		.map(([path, module]) => ({
			fileName: path.split('/').pop()?.replace('.json', '') ?? '',
			data: module.default
		}))
		.sort((left, right) => {
			const groupOrder = left.data.group.localeCompare(right.data.group, 'zh-CN');
			return groupOrder || left.data.name.localeCompare(right.data.name, 'zh-CN');
		});
	return { rulesData };
}
