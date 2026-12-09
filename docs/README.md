# 文档导航

> 文档体系的入口。本文只做导航，不重复内容。
> 「每类内容的唯一出处」对照表见 [development/doc-rules.md](development/doc-rules.md) §1。

## 从哪里开始

1. [intent.md](intent.md) — 为什么做、为谁做、不做什么
2. [spec.md](spec.md) — 做什么、验收标准、风险
3. [architecture.md](architecture.md) — 技术选型、分层、目录结构、数据流
4. [design/](design/) — 各层详细设计
5. [roadmap.md](roadmap.md) — 里程碑与顺序

想先上手使用，直接看 [usage.md](usage.md)（日常操作）与 [deployment.md](deployment.md)（构建、安装与运行）。

## 顶层文档

| 文件 | 用途 |
|---|---|
| [intent.md](intent.md) | 意图、边界、成功标准、业主决策索引 |
| [spec.md](spec.md) | 需求、验收标准、非功能需求、风险 |
| [architecture.md](architecture.md) | 技术选型与依赖清单、分层、目录结构、数据流、错误处理 |
| [deployment.md](deployment.md) | 构建、安装、Xray 配置、数据目录、升级与卸载 |
| [usage.md](usage.md) | 日常使用：配置库、编辑、校验、预览导出与快捷键 |
| [reference.md](reference.md) | Xray-core 已核实事实与出处（唯一登记处） |
| [version-compatibility.md](version-compatibility.md) | 版本兼容策略 |
| [roadmap.md](roadmap.md) | 路线图与里程碑 |
| [oq.md](oq.md) | 开放问题登记 |
| [debt.md](debt.md) | 技术债务与已知限制登记 |
| [test.md](test.md) | 测试规范 |
| [AGENTS.md](../AGENTS.md) | Agent 约定索引（仓库根） |
| [CHANGELOG.md](../CHANGELOG.md) | 变更记录（仓库根） |

## 目录

| 目录 | 内容 |
|---|---|
| [adr/](adr/) | 重大决策的完整论证（ADR-0001 ~ ADR-0010） |
| [design/](design/) | 各层详细设计：领域模型、序列化、校验、Xray 集成、存储、TUI、配置规范 |
| [development/](development/) | 开发规范：工作方式、架构规则、配置规则、TUI 规则、Go 规范、Git 规范、文档规则 |
| [legacy/](legacy/) | 原始需求，只读，不修改 |
| [reviews/](reviews/) | 对具体版本的评审记录：结论、缺陷清单、证据 |
| `plans/` | 临时实施计划，**不纳入文档体系**，其他文档不得引用 |

## 按问题找文档

| 我想知道… | 看 |
|---|---|
| 怎么安装、配置 Xray 路径、升级或卸载 | [deployment.md](deployment.md) |
| 怎么创建、导入、编辑、校验或导出配置 | [usage.md](usage.md) |
| 某个字段在 Xray 里怎么定义的 | [design/config-spec.md](design/config-spec.md)、[reference.md](reference.md) |
| 未知字段 / 未支持协议会不会丢 | [development/config-rules.md](development/config-rules.md) |
| 导入导出为什么能做到无损 | [design/serialization.md](design/serialization.md)、[adr/0005-jsonc-ordered-value-tree.md](adr/0005-jsonc-ordered-value-tree.md) |
| 校验分几级、错误码有哪些 | [design/validation.md](design/validation.md) |
| 原生校验怎么调用、有什么坑 | [design/xray-integration.md](design/xray-integration.md)、[adr/0004-native-validation-via-subprocess.md](adr/0004-native-validation-via-subprocess.md) |
| 为什么选 Go | [adr/0001-go-bubbletea-stack.md](adr/0001-go-bubbletea-stack.md) |
| 字段声明为什么放在声明表里 | [adr/0006-field-spec-single-source.md](adr/0006-field-spec-single-source.md) |
| 草稿与还原怎么设计 | [design/tui.md](design/tui.md) §3 |
| 提交前要跑什么 | [test.md](test.md) §6 |
| 现在卡在哪些问题上 | [oq.md](oq.md) |
| 有哪些已知限制和欠账 | [debt.md](debt.md) |
