# AGENTS.md

XrayForge 的 Agent 开发约定已迁移到 `docs/development/`，本文件只保留指针。

## 规范（必读）

| 内容 | 位置 |
|---|---|
| 工作方式：先对齐、验证、范围控制 | [docs/development/workflow.md](./docs/development/workflow.md) |
| 架构边界与依赖规则 | [docs/development/architecture-rules.md](./docs/development/architecture-rules.md) |
| 配置模型规则：无损、顺序、三态、凭据 | [docs/development/config-rules.md](./docs/development/config-rules.md) |
| TUI 规则 | [docs/development/tui-rules.md](./docs/development/tui-rules.md) |
| Go 代码规范 | [docs/development/go-style.md](./docs/development/go-style.md) |
| 提交与分支规范 | [docs/development/git-rules.md](./docs/development/git-rules.md) |
| 文档规则：单一登记、ADR、`plans/`、CHANGELOG | [docs/development/doc-rules.md](./docs/development/doc-rules.md) |
| 测试规范 | [docs/test.md](./docs/test.md) |

## 项目入口

| 内容 | 位置 |
|---|---|
| 意图、边界与业主决策索引 | [docs/intent.md](./docs/intent.md) |
| 需求、验收标准与风险 | [docs/spec.md](./docs/spec.md) |
| 架构设计 | [docs/architecture.md](./docs/architecture.md) |
| 路线图与里程碑 | [docs/roadmap.md](./docs/roadmap.md) |
| 开放问题 | [docs/oq.md](./docs/oq.md) |
| 技术债务与已知限制 | [docs/debt.md](./docs/debt.md) |
| Xray-core 事实出处 | [docs/reference.md](./docs/reference.md) |
| 变更记录 | [CHANGELOG.md](./CHANGELOG.md) |

## 硬性提醒

- 动手前先读 [docs/development/workflow.md](./docs/development/workflow.md)；改架构或实现前先读相关设计文档。
- Xray-core 的行为以 `reference/Xray-core` 源码为准，不做假设；事实与出处见 [docs/reference.md](./docs/reference.md)。
- 每类内容只登记在一处（对照表见 [docs/development/doc-rules.md](./docs/development/doc-rules.md) §1），不要在多处重复。
- **不得引用 `docs/plans/` 下的临时计划**；计划实施完应删除。
- 开放问题先在 [docs/oq.md](./docs/oq.md) 登记取 ID，文档中只引用 `OQ-n`。
- 不自动 push；破坏性 git 操作一律禁止（见 [docs/development/git-rules.md](./docs/development/git-rules.md)）。
