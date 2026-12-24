# 文档规则

## 1. 单一登记原则

每类内容只有一个出处，其他文档**引用**而不重述。登记对照表：

| 内容 | 唯一出处 |
|---|---|
| 为什么做、边界、成功标准、业主决策索引 | [intent.md](../intent.md) |
| 做什么、验收标准、非功能需求、风险 | [spec.md](../spec.md) |
| 技术选型、依赖清单、分层、目录结构、数据流、错误处理 | [architecture.md](../architecture.md) |
| 里程碑与路线图 | [roadmap.md](../roadmap.md) |
| 测试规范 | [test.md](../test.md) |
| 开发规范（约束与禁令） | [development/](./README.md) |
| 开放问题 | [oq.md](../oq.md) |
| 技术债务与已知限制 | [debt.md](../debt.md) |
| Xray-core 已核实事实与出处 | [reference.md](../reference.md) |
| 版本兼容策略 | [version-compatibility.md](../version-compatibility.md) |
| 构建、安装、运行、升级与卸载（用户视角） | [deployment.md](../deployment.md) |
| 日常使用流程与界面操作（用户视角） | [usage.md](../usage.md) |
| 字段级规范与待核实清单 | [design/config-spec.md](../design/config-spec.md) |
| 各层详细设计 | [design/](../design/) |
| 对具体版本的评审结论与缺陷证据 | [reviews/](../reviews/) |
| 重大决策的完整论证 | [adr/](../adr/) |
| 用户可见的变化 | [CHANGELOG.md](../../CHANGELOG.md) |

发现同一内容出现在两处时：保留一处，另一处改为链接或删除。

## 2. 引用与标注

- 文档之间用相对链接。
- 引用 Xray-core 事实时写相对对应版本源码快照的路径加行号（如对齐版本 26.12.22 的 `infra/conf/xray.go:463`），目录名不作为契约；事实本身登记在 [reference.md](../reference.md)。
- 开放问题不写「待定」「待核实」了事：先在 [oq.md](../oq.md) 登记并取 ID，文档中只引用 `OQ-n`。
- 里程碑工作项的核实清单（如字段级规范）只在 [design/config-spec.md](../design/config-spec.md) §3 展开，oq.md 只登记一条指向它的条目。

## 3. ADR

- 重大架构决策必须写 ADR：背景、决策、备选方案、后果、状态与日期。
- 决策被推翻或修订时，新建 ADR 或在原 ADR 注明修订原因，不静默改写历史。
- ADR 记录**为什么**，实现细节留在 design/。

## 4. `docs/plans/`：临时态目录

- `docs/plans/` 存放实施计划，属于**临时态**，不纳入文档体系。
- **任何正式文档都不得引用 `docs/plans/` 下的内容**（检查命令见 [test.md](../test.md) §8）。
- 计划实施完成后**应及时删除**对应文件；结论需要长期保留的，移入正式文档或 ADR。
- 目录内固定保留一个说明文件（写清本目录定位与禁令），不使用 `.gitkeep`。

## 5. CHANGELOG

- [CHANGELOG.md](../../CHANGELOG.md) 记录**用户可见的变化**：功能、行为、兼容性、以及文档体系结构的变更。
- 格式遵循 Keep a Changelog，版本号遵循 SemVer；项目未发布前使用「未发布」小节。
- 每个里程碑完成时更新（见 [roadmap.md](../roadmap.md) §6）。
- `docs/plans/` 下的临时计划不进 CHANGELOG。

## 6. 同步

- 实现变更后同步更新相关文档；文档与实现不一致时以实现为准并修正文档。
- 不声称未验证的功能已实现。

## 7. 目录约定

- `docs/legacy/` 是原始需求，只读，不修改、不删除。
- 正式文档不放实现代码；示例代码只作为说明。
