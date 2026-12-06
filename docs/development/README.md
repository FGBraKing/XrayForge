# 开发规范

> 本目录是**规范**：约束、禁令、必须遵守的约定。
> 设计机制（怎么实现）在 [architecture.md](../architecture.md) 与 [design/](../design/)；本目录只规定「必须怎样」，不重复描述机制。
> 用户级的全局约定（安全红线、工具链路径、输出与沟通）仍然适用，本目录是项目级补充。

## 文件

| 文件 | 内容 |
|---|---|
| [workflow.md](./workflow.md) | 工作方式：先对齐、一次一个目标、验证、范围控制 |
| [architecture-rules.md](./architecture-rules.md) | 架构边界与依赖规则 |
| [config-rules.md](./config-rules.md) | 配置模型的硬性规则（无损、顺序、三态、凭据） |
| [tui-rules.md](./tui-rules.md) | TUI 交互的硬性规则 |
| [go-style.md](./go-style.md) | Go 代码规范 |
| [git-rules.md](./git-rules.md) | 提交与分支规范 |
| [doc-rules.md](./doc-rules.md) | 文档规则：单一登记、ADR、`plans/`、CHANGELOG |

## 与其他文档的关系

- 测试规范不在本目录，见 [test.md](../test.md)（唯一出处）。
- 里程碑不在本目录，见 [roadmap.md](../roadmap.md)（唯一出处）。
- 开放问题不在本目录，见 [oq.md](../oq.md)（唯一出处）。
