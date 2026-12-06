# 开放问题登记

> **开放问题的唯一登记处。** 其他文档只引用 OQ 编号，不重述问题内容，避免同一问题在多处漂移。
> 登记规则见 [development/doc-rules.md](./development/doc-rules.md)。

| 字段 | 取值 |
|---|---|
| 类型 | 决策（需业主拍板）/ 核实（技术事实待查）/ 实测（需在环境里跑）/ 评估（里程碑内评估后决定） |
| 状态 | 开放 / 已关闭（必须附结论与日期）/ 阻塞 |

## 1. 已关闭

| ID | 问题 | 类型 | 结论 | 详细出处 |
|---|---|---|---|---|
| OQ-1 | 运行时与开发期依赖是否批准 | 决策 | 2026-12-07 业主批准，清单见 architecture.md §1.1 | [architecture.md](./architecture.md) §1.1 |
| OQ-2 | module path 用什么 | 决策 | 2026-12-07 决定：用 `XrayForge`。本地 `go build` / `go vet` / `go test` 均正常，**开发不需要 GitHub 账户**；只有将来需要 `go install` 远程安装、`go get` 拉取或发布时，才需改成可解析路径（如 `github.com/<账号>/XrayForge`）并同步修改 `go.mod` 与全部 import | [architecture.md](./architecture.md) §1.1 |
| OQ-3 | 分发渠道 | 决策 | 2026-12-07 决定：**默认不分发，分发暂不排期**。将来若要分发再决策渠道，届时可能需要调整 module path（见 OQ-2） | [architecture.md](./architecture.md) §1.1 |
| OQ-4 | 最低 Go 版本 | 决策 | `go 1.27`（本机 go1.27.4） | [architecture.md](./architecture.md) §1.1 |
| OQ-5 | `vmess` / `shadowsocks` 是否降为 P1 | 决策 | 保留 P0，实现顺序排在最后 | [roadmap.md](./roadmap.md) §5 |
| OQ-6 | 是否需要记录 `reference/` 的上游提交号 | 决策 | 不需要核实 git 历史；改为记录版本与获取日期 | [reference.md](./reference.md) §1.1 |
| OQ-7 | Charm 系依赖的具体版本 | 评估 | 2026-12-07 已在 `go.mod` 精确锁定：bubbletea/v2 v2.2.0、bubbles/v2 v2.2.2、lipgloss/v2 v2.1.1、huh/v2 v2.0.3、go-cmp v0.7.0；间接依赖由 `go.sum` 锁定。已按 v2 API 验证 `View() tea.View`、`KeyPressMsg`、`tea.Quit` | [architecture.md](./architecture.md) §1.1 |
| OQ-13 | 是否支持 Windows | 决策 | 首版不支持（目标平台 macOS / Linux；假 `xray` 测试脚本为 shell） | [design/xray-integration.md](./design/xray-integration.md) §7 |

## 2. 开放

| ID | 问题 | 类型 | 下一步 / 触发条件 | 详细出处 |
|---|---|---|---|---|
| OQ-8 | 注释保留成本过高时是否降级 | 评估 | 触发条件：M2 评估。若降级必须先提 ADR 修订 [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)，不得在实现中静默降级 | [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md) |
| OQ-9 | `certificateFile` 是否在 Build 阶段读取 | 实测 | 2026-12-07 M0.5 已提前实测确认：会。真实 `xray run -test` 校验含 `certificateFile: /etc/ssl/private/fullchain.cer` 的官方示例时，在 TLS Build 阶段因文件不存在失败，输出 `failed to parse certificate … no such file or directory`；现有 `certificate` 关键词已将其归为 `xray.env_missing`。M4 仍需补自动化回归用例并更新 [xray-integration.md](./design/xray-integration.md) §5 的「未实测」表述 | [design/xray-integration.md](./design/xray-integration.md) §5 |
| OQ-10 | 是否实施 `tools/specgen` | 评估 | M1 评估后决定；不实施不影响其他设计 | [ADR-0007](./adr/0007-specgen-dev-tool.md) |
| OQ-11 | 是否需要「显式写 `null`」的表单入口 | 核实 | 取决于是否存在「必须显式写 `null` 才有意义」的字段；当前倾向不提供入口，只保留导入的 `null` | [design/serialization.md](./design/serialization.md) §9、[design/tui.md](./design/tui.md) §4.4 |
| OQ-12 | 字段级规范待核实清单 | 核实 | 逐项见 [design/config-spec.md](./design/config-spec.md) §3（M1-1 ~ M1-15），**本表不复制内容**；语义、引用、凭据、段级约束相关的待核实项也归入该清单 | [design/config-spec.md](./design/config-spec.md) §3 |
| OQ-14 | 诊断日志轮转参数（3 份 × 1 MB）是否合适 | 评估 | 低优先；M6 走查后确认 | [architecture.md](./architecture.md) §7.4 |
| OQ-15 | 回收站保留策略（最近 50 份 / 90 天）是否合适 | 评估 | 低优先；M5 走查后确认 | [design/storage.md](./design/storage.md) §3.3 |
| OQ-16 | 导出覆盖时 `.bak` 只保留一份是否够用 | 评估 | 低优先；M5 走查后确认 | [design/storage.md](./design/storage.md) §3.1 |
| OQ-17 | 界面测试工具用什么 | 决策 | 2026-12-07 选定方案 A：直接驱动 `App.Update(tea.Msg)` / `App.View()`，标准 `testing` 断言；暂不引入 golden 依赖。已覆盖导航、草稿、还原、跳转、三选一、缩放。真实终端冒烟仍用伪终端人工/脚本走查。结论同步 [test.md](./test.md)、[architecture.md](./architecture.md) §1.1、[design/tui.md](./design/tui.md) §8 | [design/tui.md](./design/tui.md) §8 |
| OQ-18 | M0.5 遗留实现债务何时清偿 | 评估 | 不阻塞 B3/B4 规范整理，B5~B9 按对应模块清偿：① `domain.ProtocolExists` 只是示例协议子集，M1 必须以 26.11.9 loader 全量清单替换；② 引用校验目前仅扫描未建模的 `routing.rules[].inboundTag/outboundTag` 原始值，balancer/selector 等待 routing 正式建模（B6）；③ 入站快照使用「条目指针 + 值树」，列表 J/K 排序后需迁移键（B9）；④ `port` 表单仅接受整数，PortList 的字符串/区间/数组形态待通用值类型（B5）；⑤ `users/clients` 只读透传，协议表单在 B9 完善；⑥ 原生校验版本探测尚未接入设置页（B8/B9）；⑦ 当前无配置文件列表/导入对话框，启动参数导入仅为切片入口（B8/B9）；⑧ `jsonx` 注释保留了段前/行尾位置，但空行不保证、数组元素间注释挂在元素上，M2 全量样本需继续验证 | [roadmap.md](./roadmap.md) M0.5 结论 |

## 3. 维护规则

- 新增开放问题时先在此登记并分配 ID，再在相关文档中引用该 ID；不要在文档里写「待定」而不登记。
- 关闭问题时必须写结论与日期，并同步更新引用它的文档（去掉「待」字样）。
- 属于**里程碑工作项**的核实清单（如字段级规范）不在此展开，只登记一条指向清单所在文档的条目，避免两处维护。
