# 变更记录

本文件记录**用户可见的变化**：功能、行为、兼容性，以及文档体系结构的变更。
格式遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [SemVer](https://semver.org/lang/zh-CN/)。
规则见 [docs/development/doc-rules.md](./docs/development/doc-rules.md) §5。

项目尚未发布任何版本；首个版本号在 M6 完成后确定（预计 `0.1.0`）。

## 未发布

### 工程基线

- 初始化 Go module（`XrayForge`，Go 1.27.4），精确锁定 Bubble Tea v2 / Bubbles v2 / Lip Gloss v2 / huh v2 / go-cmp 版本。
- 建立 `internal/{jsonx,domain,serialization,validation,xray,storage,app,tui}` 分层骨架与 `cmd/xrayforge` 入口。
- 新增架构测试：包级依赖矩阵、禁止模块级可变状态，并用内联违规样本自检检测能力。
- 新增 `.golangci.yml`（govet、staticcheck、errcheck、ineffassign、unused、gofmt、goimports）与 Go 产物忽略规则。
- 空 TUI 可显示占位界面，Ctrl+Q 退出。

### 文档体系

- 建立文档基线：`intent`、`spec`、`architecture`、`reference`、`version-compatibility`、`roadmap`、`oq`、`test`、`development/*`、`adr/*`、`design/*`。
- 收敛 `AGENTS.md` 为指针索引，正文移入 `docs/development/`。
- 里程碑从 `development-plan.md` 迁至 `docs/roadmap.md`；测试规范从 `design/testing.md` 迁至 `docs/test.md`；两者原文件删除。
- 新增 `docs/plans/` 作为临时实施计划目录（不纳入文档体系，不得被正式文档引用）。
- 新增仓库根 `README.md`、`docs/README.md`（文档导航）与 `docs/plans/README.md`（临时目录定位与禁令，替代 `.gitkeep`）。

### 决策

- 技术栈定为 Go + Bubble Tea v2 / huh v2（[ADR-0001](./docs/adr/0001-go-bubbletea-stack.md)），原 Python + Textual 方案废弃。
- 自写 JSONC scanner 与有序值树，保留注释、键顺序、键拼写与原始字面量（[ADR-0005](./docs/adr/0005-jsonc-ordered-value-tree.md)）。
- 字段声明表是键名与约束的唯一事实来源，结构体不参与编解码（[ADR-0006](./docs/adr/0006-field-spec-single-source.md)）。
- 开发期可用 `tools/specgen` 生成字段清单草稿，不进发行二进制（[ADR-0007](./docs/adr/0007-specgen-dev-tool.md)）。
- 首版只对齐 Xray-core 26.11.9（[ADR-0003](./docs/adr/0003-single-version-alignment.md)）；原生校验通过子进程调用（[ADR-0004](./docs/adr/0004-native-validation-via-subprocess.md)）。

### 事实修正（对照 `reference/Xray-core` 26.11.9）

- 顶层 `reverse` 段已移除（非 `null` 即导致启动失败），原文档记为「存在」。
- Xray 接受 `//`、`/* */`、`#` 注释；官方示例库 98 个配置文件全部是 `.jsonc`，无 `.json`。
- 键匹配不区分大小写（示例 `loglevel` 对应源码 `logLevel`），需保留原始拼写。
- `xray run -test` 会读取 geo 资产、不监听端口；`XRAY_LOCATION_CONF` 指向的目录会被并入配置，调用时必须排除。
