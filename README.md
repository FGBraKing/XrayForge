# XrayForge

终端里的 **Xray-core 配置构建器与管理器**：用结构化的表单、菜单和向导创建、编辑、校验、导入导出 Xray-core 的 JSON 配置，而不必手写 JSON。

> **状态**：最新发布版本为 `0.2.1`（2026-12-11 发布）；`dev` 分支正在推进 `0.3.0`（对齐 Xray-core 26.12.22 与开源合规）。发布点、复核快照与后续进度见 [docs/roadmap.md](docs/roadmap.md) §2。

## 定位

- **是**：配置管理工具——创建、导入、编辑、导出、校验，以及调用 Xray-core 做原生校验。
- **不是**：代理客户端、网络服务、订阅管理、远程部署、Web 界面或桌面 GUI。

意图、边界与成功标准见 [docs/intent.md](docs/intent.md)；需求与验收标准见 [docs/spec.md](docs/spec.md)。

## 设计目标

- **无损往返**：导入 → 编辑 → 导出，未知字段、键顺序、键的原始拼写、注释都保持原样。
- **规范驱动**：字段、类型、必填性、默认值均以 Xray-core 源码为准；未核实的字段可以编辑但不产生校验规则——宁可少报，不误报。
- **多级校验**：结构 → 字段 → 语义 → 引用 → 版本 → Xray-core 原生（`xray run -test`），问题定位到配置路径并给出修复建议。
- **键盘优先的 TUI**：层级导航、表单、列表编辑、协议向导、JSON 预览。

## 文档

全部文档导航见 **[docs/README.md](docs/README.md)**。常用入口：

| 我想知道… | 看 |
|---|---|
| 怎么安装、运行、配置 Xray | [docs/deployment.md](docs/deployment.md) |
| 怎么使用配置库、编辑、校验与导出 | [docs/usage.md](docs/usage.md) |
| 做什么、怎么验收 | [docs/spec.md](docs/spec.md) |
| 怎么分层、依赖什么 | [docs/architecture.md](docs/architecture.md) |
| 现在到哪一步、下一步做什么 | [docs/roadmap.md](docs/roadmap.md) |

## 快速开始

```bash
CGO_ENABLED=0 go build -trimpath -o xrayforge ./cmd/xrayforge
install -m 0755 xrayforge ~/.local/bin/xrayforge
xrayforge
```

运行时不需要网络访问；原生校验需另装 Xray-core，详见 [docs/deployment.md](docs/deployment.md) §4.1。

## 开发

- 贡献指南：[CONTRIBUTING.md](CONTRIBUTING.md)
- Agent 约定索引：[AGENTS.md](AGENTS.md)
- 开发规范（约束与禁令）：[docs/development/](docs/development/)
- 测试规范与提交前检查命令：[docs/test.md](docs/test.md)
- 安全策略与漏洞上报：[SECURITY.md](SECURITY.md)
- 变更记录：[CHANGELOG.md](CHANGELOG.md)

环境要求：Go 1.27.4 或更高（见 `go.mod`），不启用 CGO。

`reference/` 下的 Xray-core 源码与官方示例**不入库**（体积大、只读），获取方式见 [docs/reference.md](docs/reference.md) §1.2；规范整理与往返测试依赖它们。

## 目录

```
cmd/            可执行入口
internal/       各层实现
docs/           文档
reference/      Xray-core 源码与官方示例，只读，不入库
```

完整的规划目录结构见 [docs/architecture.md](docs/architecture.md) §4。

## 开源许可

- 项目代码、测试与文档采用 [Apache License 2.0](LICENSE)。
- 仓库内来自 `XTLS/Xray-examples` 的 99 份往返测试样本、28 份内置模板与抽取的协议正例
  适用 **CC BY-SA 4.0**，不属于 Apache-2.0 授权范围；署名、修改说明与许可链接见
  [NOTICE](NOTICE)。这些示例中的 UUID、密码、邮箱与 IP 均为上游公开示例值，
  **不得用于生产配置**。
- 应用数据目录 `~/.xrayforge/` 以明文保存配置凭据，请勿提交真实配置或 `.bak` 导出文件；
  详见 [SECURITY.md](SECURITY.md)。
