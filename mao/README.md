# mao

`mao` 是模板生成引擎，可构建为 Go/WASM 在浏览器中运行，也可在 Go 测试中直接验证渲染结果。

## 输入格式

前端向 `genZip` 传递 JSON 字符串：

```json
{
	"name": "模板名称",
	"data": {
		"规则中定义的 key": {
			"type": "text",
			"value": "字段值"
		}
	}
}
```

`type` 支持 `text` 和 `file`。文件值使用 Base64；多选字段的 `value` 是字符串数组。

## 输出格式

`genZip` 返回 JSON 字符串：

```json
{
	"fileName": "项目.zip",
	"data": "Base64 编码的 ZIP",
	"error": ""
}
```

浏览器负责把 `data` 解码后下载，不应再把返回值直接当作 Base64 字符串。

## 渲染链

1. 加载并校验全部 JSON 规则。
2. 按名称选择规则并归一化前端字段。
3. 执行当前规则的 `.process.js`。
4. 遍历模板、应用路径规则并展开 Go `text/template`。
5. 对符合条件的文件执行 `.render.js`。
6. 处理动态文件、用户上传文件和 ZIP 路径安全校验。

完整规则契约见仓库根目录的 `Rules.md`。
