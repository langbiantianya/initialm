# 模板规则约定

本文档定义 `mao/assets/rules/*.json` 与 `mao/assets/template/*` 的契约。规则的消费方是
`mao/cmd/rules`、`mao/cmd/template` 和 Svelte 前端。

## 1. 目录与命名

规则文件和模板目录一一对应：

```text
mao/assets/rules/<模板名称>.json
mao/assets/template/<模板名称>/
```

- `<模板名称>` 必须相同。
- 规则文件名同时是前端预处理钩子的查找名称。
- 模板目录名称不包含扩展名和额外后缀。
- 所有模板文件都位于模板目录内，渲染后的路径相对于模板目录根节点。
- 模板中如果包含 `go.mod`，打包时 Go 会忽略其上级目录，因此源文件需要改名，并在
  `path` 中改回 `go.mod`。当前约定使用 `go.modd`。

## 2. 规则文件基本结构

```json
{
	"version": 1,
	"name": "go web基础模板",
	"group": "web 模板",
	"outputName": "{{.HelloText}}.zip",
	"components": [],
	"variable": [],
	"dynamicFiles": [],
	"path": []
}
```

| 字段           | 必填 | 说明                                       |
| -------------- | ---- | ------------------------------------------ |
| `version`      | 是   | 规则协议版本，当前只支持 `1`。             |
| `name`         | 是   | 前端展示名称，也是后端查找规则的唯一键。   |
| `group`        | 是   | 前端分组名称。                             |
| `outputName`   | 是   | ZIP 下载文件名模板，使用 `text/template`。 |
| `components`   | 是   | 前端表单组件，不能为空。                   |
| `variable`     | 否   | 文件内容渲染和文件替换规则。               |
| `dynamicFiles` | 否   | 根据表单数组逐项渲染并生成多个文件。       |
| `path`         | 否   | ZIP 内路径、文件名和条件写入规则。         |

规则在应用启动时加载和校验。以下情况会直接判定规则无效：

- `version` 不是 `1`。
- 模板目录不存在。
- `name`、`group`、`outputName` 或 `components` 为空。
- 组件 `key` 重复，或使用未知组件类型。
- 选择组件的 `options` 为空，或 `option.label`、`option.value` 为空。
- `select` 组件配置了多个默认选项。
- 组件的 `when` 条件为空，或 `condition.key`、`condition.equals` 为空。
- 某个 `option.when` 条件为空。
- `file`、`generated` 类型的变量没有 `key`。
- 路径规则没有可执行的 `target`、`valueKey` 或条件。

## 3. 表单组件

组件按 `components` 数组顺序展示。`key` 在单个规则内必须唯一，并作为字段传给后端。

目前支持以下类型：

- `text`：单行文本输入。
- `password`：密码输入，前端使用密码框遮罩内容。
- `textarea`：多行文本输入，适合证书、私钥等较长内容。
- `file`：文件输入，前端读取为 Base64。
- `select`：下拉选择。
- `checkbox`：多选，提交时为字符串数组。
- `sso-environments`：多环境编辑器，支持添加任意数量、任意名称的环境。

```json
{
	"label": "运行环境",
	"tips": "选择项目运行环境",
	"type": "select",
	"key": "Runtime",
	"options": [
		{ "label": "本地", "value": "local", "default": true },
		{ "label": "云端", "value": "cloud" }
	],
	"validate": {
		"required": true
	}
}
```

`options[].default` 用于指定默认选项。`select` 最多只能有一个默认项；没有默认项时，
浏览器默认选中第一项。

### 条件显示

组件可通过 `when` 根据其他字段的当前值决定是否显示。多个条件之间是“且”关系，
每个条件内部的 `equals` 数组是“或”关系：

```json
{
	"label": "部署说明",
	"type": "textarea",
	"key": "DeployNotes",
	"when": [
		{ "key": "Runtime", "equals": ["cloud"] },
		{ "key": "EnableDeployNotes", "equals": ["true"] }
	],
	"validate": { "required": true }
}
```

上例只有在运行环境为云端且启用了部署说明时才显示并校验该字段。条件的 `key`
应指向同一规则中排在当前组件之前的字段。选择变化后，前端会重新计算可见组件和选项；
不再可见的字段不会出现在提交给生成器的数据中，因此 `.process.js`、`variable` 和
`path` 不应依赖被隐藏的字段。

选项也可以使用 `when` 条件，从同一下拉框中过滤不适用于当前场景的协议或模式：

```json
{
	"label": "部署目标",
	"type": "select",
	"key": "DeployTarget",
	"options": [
		{
			"label": "Docker",
			"value": "docker",
			"default": true,
			"when": [{ "key": "Runtime", "equals": ["cloud"] }]
		},
		{
			"label": "本地二进制",
			"value": "binary",
			"when": [{ "key": "Runtime", "equals": ["local"] }]
		},
		{
			"label": "容器编排",
			"value": "kubernetes",
			"when": [{ "key": "Runtime", "equals": ["cloud"] }]
		}
	]
}
```

当上游选择变化导致当前选项不再可用时，前端会切换到当前可用选项中第一个带
`default` 的选项；没有默认选项时切换到第一项。切换模板时，表单恢复为新规则的默认值。

`text`、`password`、`textarea`、`file`、`select`、`checkbox` 都支持 `when`，
`select` 和 `checkbox` 的 `options` 还支持选项级 `when`。

### 校验

`validate.required` 表示必填。`validate.validatorExpr` 目前只支持正则表达式：

```json
{
	"validate": {
		"required": true,
		"validatorExpr": {
			"type": "pattern",
			"rule": "^[A-Za-z][A-Za-z0-9_-]*$",
			"message": "只能使用字母、数字、下划线和中划线，且必须以字母开头"
		}
	}
}
```

旧规则中的 `ValidatorExpr` 仍兼容，但新规则必须使用 `validatorExpr`。

## 4. 字段值处理

规则不提供 `derived` 字段，也不注册模板专用的 Go 函数。字段归一化、依赖映射、URL
拼接和条件替换值都由 Go 在开始渲染时加载的 JavaScript Hook 完成。Svelte 只负责
交互和收集原始表单值。

例如规则在 Go 渲染前把原始值 `ProjectName: " My Project "` 转换为：

```js
{
  ProjectName: 'My Project',
  ProjectSlug: 'my-project'
}
```

因此规则 JSON 只需要声明输入字段，模板可以直接读取 `ProjectName`、`ProjectSlug`、
`Dependencies`、`Environments` 等已经处理完成的字段。Go 侧仅负责将最终字段展开到
模板文本，不负责计算这些字段。

## 5. 文件渲染

`variable` 控制模板文件内容；`path` 只控制 ZIP 内路径，不改变源文件查找路径。

```json
"variable": [
  { "filePath": "main.go", "type": "text" },
  { "filePath": "src/main/resources/custom.properties", "key": "CustomProperties", "type": "file" }
]
```

### 文件匹配

`filePath` 是相对于模板目录的路径，不允许以 `/` 开头。

- 普通字符串按完整路径匹配。
- `text` 类型可使用 Go `path.Match` 单段通配符，例如 `docs/*.md`。
- `file` 和 `generated` 类型必须使用具体路径，不能包含 `*`、`?` 或字符组。
- 匹配成功后才能应用对应的 `text`、`file` 或 `generated` 规则。

### 类型

| `type`      | 行为                                                                                              |
| ----------- | ------------------------------------------------------------------------------------------------- |
| `text`      | 用 Go `text/template` 渲染文件内容。省略 `type` 时默认为 `text`。                                 |
| `file`      | 将表单 `key` 对应的 Base64 文件解码后写入 `filePath`。如果 ZIP 中已有同名文件，则替换；否则追加。 |
| `generated` | 将 process Hook 或表单字段 `key` 的字符串内容写入 `filePath`，用于替换模板中的占位文件。          |

`text/template` 使用 `missingkey=error`，因此模板中的字段必须存在。需要输出字面量
`{{hosts}}` 时，应写成 `{{"{{hosts}}"}}`，不能依赖渲染器特殊处理。

`file` 和 `generated` 类型必须提供 `key`。

生成 ZIP 时普通文件权限为 `0644`，`gradlew`、`.sh` 和 `.py` 文件权限为 `0755`，解压后
可直接修改源码并执行构建脚本。

## 6. 路径规则

`path` 按数组顺序应用。`source` 是相对于模板目录的完整路径或路径中的关键字，所有出现
位置都会被替换。

```json
"path": [
  { "source": "moduleName", "valueKey": "ModuleName" },
  { "source": "go.modd", "target": "go.mod" },
  { "source": "vscode", "target": ".vscode" }
]
```

- 固定替换使用 `source` + `target`。
- 动态替换使用 `source` + `valueKey`，替换值来自表单或 process Hook 生成的最终字段。
- `valueKey` 的值为空时生成失败。
- 目录和文件都会执行同一组路径规则。
- 生成后的路径不得是绝对路径，也不得包含 `..`。

### 条件路径

可以为路径规则增加条件。只有当路径包含 `source` 时才判断条件；条件不满足时，该目录或
文件不会写入 ZIP。

```json
{
	"source": "optional-assets",
	"whenKey": "IncludeAssets",
	"whenValues": ["true"]
}
```

上例中，`IncludeAssets` 不是 `true` 时，所有包含该目录片段的路径都会被跳过。条件规则可以
不设置 `target`。

## 7. Go JavaScript Hooks

规则目录提供统一的浏览器 JavaScript 运行时：

```text
mao/assets/rules/runtime.js                  # 通用 Hook 执行器
mao/assets/rules/<规则文件名>.runtime.js      # 当前规则的业务运行时
mao/assets/rules/<规则文件名>.process.js
mao/assets/rules/<规则文件名>.render.js
```

Go/WASM 在渲染时自行读取并执行这些文件。Svelte 不加载 Hook、不注册 Hook，也不执行字段
转换或文件替换。`runtime.js` 只提供注册、执行、路径匹配和通用表单值读取能力；依赖、
部署和构建脚本等规则业务逻辑必须放在对应的 `<规则文件名>.runtime.js` 中。

Go 加载 `.process.js` 或 `.render.js` 前，会先加载同名的 `<规则文件名>.runtime.js`。
与该规则无关的 runtime 文件不会执行。

### 表单值处理 Hook

`<规则文件名>.process.js` 在模板渲染前执行一次，负责生成多个文件共用的最终字段。
没有该文件时，Go 直接使用前端提交的原始字段。Hook 使用普通脚本格式：

```js
(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('example');
	runtime.registerProcess('example', ({ values }) => ruleRuntime.processValues(values));
})();
```

请求对象包含 `ruleFileName`、`values` 和 `rule`。处理器必须同步返回普通字段对象，不能
返回 Promise。Go 会将返回值作为后续模板渲染使用的完整字段集合。

`runtime.js` 只提供以下通用能力：

| 函数/API               | 说明                             |
| ---------------------- | -------------------------------- |
| `registerRuntime`      | 注册当前规则的业务运行时。       |
| `getRuntime`           | 获取当前规则已注册的业务运行时。 |
| `registerProcess`      | 注册表单值处理 Hook。            |
| `registerRender`       | 注册文件渲染 Hook。              |
| `helpers.fieldText`    | 展开表单值并转换为文本。         |
| `helpers.fieldContent` | 解码文件表单字段并返回文本内容。 |

规则业务运行时示例：

```js
(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const fieldText = runtime.helpers.fieldText;

	function processValues(values) {
		return { ...values, ExampleValue: fieldText(values.ExampleValue).trim() };
	}

	runtime.registerRuntime('example', { processValues });
})();
```

### 文件渲染 Hook

需要在单个文件上做额外处理时，使用：

```text
mao/assets/rules/<规则文件名>.render.js
```

Go/WASM 每个 `text` 或 `generated` 文件完成模板展开后、写入 ZIP 前，会自行读取
`mao/assets/rules/runtime.js`、当前规则的 `.runtime.js` 和规则 Hook，通过浏览器
JavaScript 引擎执行。
Svelte 不参与 Hook 的加载和分发。钩子是同步函数，不能返回 `Promise`。

请求对象包含：

| 字段           | 说明                                |
| -------------- | ----------------------------------- |
| `ruleFileName` | 当前规则文件名。                    |
| `sourcePath`   | 模板中的源文件路径。                |
| `targetPath`   | 应用 `path` 后准备写入 ZIP 的路径。 |
| `content`      | Go 模板展开后的文件内容。           |
| `values`       | `process.js` 处理后的最终字段。     |
| `rule`         | 当前规则的完整 JSON 数据。          |

Hook 文件通过运行时注册函数，按源文件路径匹配；先匹配精确路径，再匹配 `*`、`**`
通配符：

```js
(() => {
	const runtime = globalThis.__gendk_rule_runtime;
	const ruleRuntime = runtime.getRuntime('example');
	runtime.registerRender('example', {
		'main.go': ({ content, values }) => ({
			content: ruleRuntime.renderMain(content, values)
		}),
		'src/main/resources/*.yaml': ({ content }) => ({
			content,
			path: 'config/application.yaml'
		})
	});
})();
```

也可以注册 `renderFile(request)` 作为没有匹配到具体文件时的统一处理器。返回值可以是：

- 字符串：作为新的文件内容。
- `{ content?, path?, skip? }`：分别修改内容、ZIP 路径或跳过该文件。
- `null` 或 `undefined`：保持原内容与原路径。

所有路径仍会执行 ZIP 安全校验。文件钩子抛出异常时，本次生成会终止并把错误显示给用户。

## 8. 动态文件

`dynamicFiles` 用于把表单中的数组逐项渲染成独立文件。示例为任意用户自定义环境生成
`deploy-<环境名>.yml`：

```json
"dynamicFiles": [
  {
    "template": "deploy/environment.yml.tpl",
    "itemsKey": "Environments",
    "pathTemplate": "deploy/{{.Env.Name}}.yml"
  }
]
```

- `template` 是模板目录内的具体路径，生成时不会作为普通文件写入 ZIP。
- `itemsKey` 指向 process Hook 生成的数组字段。
- 每个数组项作为 `.Env` 传给模板，`pathTemplate` 也使用同一渲染上下文。
- 环境名称由用户输入，可包含字母、数字、下划线、中划线和点，且不能重复。

## 9. 完整渲染顺序

一次生成严格按以下顺序执行：

1. 浏览器读取 `components` 并生成表单。
2. 根据当前表单值计算组件级和选项级 `when`，只展示匹配的字段和选项。
3. `file` 字段读取为 Base64；`checkbox` 字段读取为字符串数组；隐藏字段不提交。
4. 前端在没有业务转换的情况下调用 Go 的 `genZip`。
5. Go 加载 `runtime.js`、当前 `<规则名>.runtime.js` 和 `.process.js`，生成最终字段。
6. Go 遍历模板目录，对每个路径应用 `path`。条件不满足则跳过。
7. 根据 `variable` 将最终字段展开到文件内容。
8. 对每个 `text` 或 `generated` 文件加载当前规则的 `.render.js` 并执行 Hook。
9. 根据 `dynamicFiles.itemsKey` 逐项渲染模板并写入动态路径。
10. 没有内容规则的二进制文件和由 `file` 追加的新文件直接写入 ZIP。
11. 使用 `outputName` 渲染下载文件名并生成 ZIP。

## 10. 完整规则示例

```json
{
	"version": 1,
	"name": "go web基础模板",
	"group": "web 模板",
	"outputName": "{{.ProjectName}}.zip",
	"components": [
		{
			"label": "项目名称",
			"tips": "demo",
			"type": "text",
			"key": "ProjectName",
			"validate": { "required": true }
		},
		{
			"label": "模块名称",
			"tips": "demo",
			"type": "text",
			"key": "ModuleName",
			"validate": { "required": true }
		},
		{
			"label": "运行环境",
			"tips": "项目运行环境",
			"type": "select",
			"key": "Runtime",
			"options": [
				{ "label": "本地", "value": "local", "default": true },
				{ "label": "云端", "value": "cloud" }
			],
			"validate": { "required": true }
		},
		{
			"label": "可选资源",
			"tips": "是否生成可选资源目录",
			"type": "select",
			"key": "IncludeAssets",
			"options": [
				{ "label": "是", "value": "true" },
				{ "label": "否", "value": "false", "default": true }
			],
			"validate": { "required": true }
		}
	],
	"variable": [
		{ "filePath": "README.md", "type": "text" },
		{ "filePath": "main.go", "type": "text" },
		{ "filePath": "config/application.yaml", "type": "text" }
	],
	"path": [
		{ "source": "moduleName", "valueKey": "ModuleName" },
		{ "source": "ProjectName", "valueKey": "ProjectName" },
		{ "source": "gitignore", "target": ".gitignore" },
		{
			"source": "optional-assets",
			"whenKey": "IncludeAssets",
			"whenValues": ["true"]
		}
	]
}
```
