# initialm

`initialm` 是一个纯浏览器项目生成器框架，由 [gendk](https://github.com/langbiantianya/gendk) 演化而来。它使用 Svelte 提供交互，使用 Go/WASM 渲染模板，并允许 Go 在渲染过程中调用规则目录内的 JavaScript Hook 处理复杂字段和单个文件。

## 已支持

- JSON 规则加载、启动时校验、模板分组和下载文件名模板。
- 文本、密码、多行文本、文件、下拉框、多选框和多环境编辑器。
- 组件级与选项级条件显示。
- Go/WASM 在渲染前执行 `.process.js`，逐文件执行 `.render.js`。
- 动态文件、条件路径、文件替换和脚本权限保留。
- PWA 离线缓存和 Cloudflare 部署配置。

示例规则和模板位于：

```text
mao/assets/rules/
mao/assets/template/
```

规则契约见 [Rules.md](Rules.md)，Hook 说明见 [PROCESS_HOOKS.md](mao/assets/rules/PROCESS_HOOKS.md) 和 [RENDER_HOOKS.md](mao/assets/rules/RENDER_HOOKS.md)。

## 开发

环境要求：

- Go 1.25.3+
- Node.js 22 或更新版本
- GNU Make

安装依赖：

```shell
npm install
cd mao && go mod tidy && cd ..
```

开发、构建和检查：

```shell
npm run dev
npm run check
npm run test:runtime
npm run test:wasm
npm run validate:templates
npm run build
```

`npm run test` 相关脚本会先生成 `static/wasm/app.wasm`。Go 缓存默认写入 `/tmp/initialm-go-cache`，避免开发环境中的缓存目录权限问题。

## 新增模板

1. 在 `mao/assets/rules/` 添加与模板同名的 JSON 规则。
2. 在 `mao/assets/template/` 添加同名模板目录。
3. 需要字段转换时添加 `<规则名>.runtime.js` 和 `<规则名>.process.js`。
4. 需要逐文件后处理时添加 `<规则名>.render.js`。
5. 执行 `npm run validate:templates` 验证生成结果。

## 部署

项目继续使用 SvelteKit adapter 与 `wrangler.jsonc`，可按 [SvelteKit adapters](https://svelte.dev/docs/kit/adapters) 的说明部署到 Cloudflare 或其他目标平台。
