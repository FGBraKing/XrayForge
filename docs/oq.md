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
| OQ-7 | Charm 系依赖的具体版本 | 评估 | 2026-12-07 已在 `go.mod` 精确锁定：bubbletea/v2 v2.2.0、bubbles/v2 **v2.0.0**（indirect）、lipgloss/v2 v2.1.1、huh/v2 v2.0.3、go-cmp v0.7.0；间接依赖由 `go.sum` 锁定。2026-12-07 复核更正：原文 bubbles v2.2.2 与 `go.mod` 不符，以 `go.mod` 为准。已按 v2 API 验证 `View() tea.View`、`KeyPressMsg`、`tea.Quit` | [architecture.md](./architecture.md) §1.1 |
| OQ-13 | 是否支持 Windows | 决策 | 首版不支持（目标平台 macOS / Linux；假 `xray` 测试脚本为 shell） | [design/xray-integration.md](./design/xray-integration.md) §7 |
| OQ-8 | 注释保留成本过高时是否降级 | 评估 | 2026-12-07 M2 结论：**不降级**。已保留段前/行尾/数组元素间/容器闭合前注释；96 个可解析官方样本和手工边界样本往返值树等价。空行仍不保证、注释写回采用规范化缩进，作为已知限制由 OQ-18⑧ 跟踪 | [ADR-0005](./adr/0005-jsonc-ordered-value-tree.md) |
| OQ-17 | 界面测试工具用什么 | 决策 | 2026-12-07 选定方案 A：直接驱动 `App.Update(tea.Msg)` / `App.View()`，标准 `testing` 断言；暂不引入 golden 依赖。已覆盖导航、草稿、还原、跳转、三选一、缩放。真实终端冒烟仍用伪终端人工/脚本走查。结论同步 [test.md](./test.md)、[architecture.md](./architecture.md) §1.1、[design/tui.md](./design/tui.md) §8 | [design/tui.md](./design/tui.md) §8 |
| OQ-9 | `certificateFile` 是否在 Build 阶段读取 | 实测 | 2026-12-07 确认：会。真实 `xray run -test` 在 TLS Build 阶段读取，缺失时输出 `failed to parse certificate … no such file or directory`；M4 已加入真实二进制自动化回归（`TestRealBinaryIntegration`，由 `XRAYFORGE_TEST_XRAY` 启用），validation 将其归类为 `xray.env_missing` warning | [design/xray-integration.md](./design/xray-integration.md) §5 |
| OQ-23 | spec N-10「解析 + 编码 < 50 ms」无基准测试 | 实测 | 2026-12-07 关闭：已补 `BenchmarkCommonConfigParseEncode` / `BenchmarkCommonConfigDecodeEncode`（40 入站、40 出站、150 规则），实测 281.2 µs / 890.3 µs，均 < 50 ms，N-10 达成；数据只登记在 test.md §9.4 | [test.md](./test.md) §9.4 |
| OQ-24 | 覆盖率门槛「其余包 ≥ 70%」与 `domain` 实测不符 | 评估 | 2026-12-07 关闭：门槛改为按包分档（`app`/`tui` ≥ 50%、`domain` ≥ 55%、其余 ≥ 70%），复测各包均达标；数字与门槛只登记在 test.md §9.2 | [test.md](./test.md) §9.2 |
| OQ-22 | `vnext` / `servers` 旧形态如何处置 | 决策 | 2026-12-08 业主裁决后关闭：不做旧形态结构化编辑，改为「旧 → 扁平」一键迁移（CB-22）；导入仍无损原样，用户显式触发并先预览确认。事实依据：源码出站结构无旧 JSON 键，本机 26.11.9 二进制仍兼容数字端口旧形态（见 ADR-0008 与 `TestLegacyOutboundFormsNativeStatus`） | [ADR-0008](./adr/0008-legacy-outbound-migration.md)、[spec.md](./spec.md) §4.2 |
| OQ-21 | M7 后仍未结构化的 P1/P2 交互何时清偿 | 评估 | 2026-12-07 业主裁决后关闭：① 协议向导 CB-19 已完成（M7 收尾）；② `vnext`/`servers` 旧形态不做结构化编辑，改为用户显式的一键迁移（OQ-22 已关闭，见 ADR-0008）；③ 字段级精确聚焦受 huh v2 无公开 API 限制，不做；④ V-5 字段级 `since/until` **保持现状**——`version-compatibility.md` §4（ADR-0003）规定首版全留空、`version.unsupported_field` 不触发，不提 ADR、不实现；⑤ 真实终端七项走查已记录于 `test.md` §7.3（5 项逐帧通过，三选一退出与注释保留由自动化覆盖）；⑥ 回收站单份恢复已完成（M7 收尾）；⑦ Reverse 表单是 P2，不提供。表中 P1 表示目标优先级，不代表均已实现。 | [spec.md](./spec.md) §4.2、[test.md](./test.md) §7 |

## 2. 开放

| ID | 问题 | 类型 | 下一步 / 触发条件 | 详细出处 |
|---|---|---|---|---|
| OQ-10 | 是否实施 `tools/specgen` | 评估 | M1 评估后决定；不实施不影响其他设计 | [ADR-0007](./adr/0007-specgen-dev-tool.md) |
| OQ-11 | 是否需要「显式写 `null`」的表单入口 | 核实 | 取决于是否存在「必须显式写 `null` 才有意义」的字段；当前倾向不提供入口，只保留导入的 `null` | [design/serialization.md](./design/serialization.md) §9、[design/tui.md](./design/tui.md) §4.4 |
| OQ-12 | 字段级规范待核实清单 | 核实 | 逐项见 [design/config-spec.md](./design/config-spec.md) §3（M1-1 ~ M1-15），**本表不复制内容**；M3 后剩余主要是传输子结构、policy levels、DNS hosts、routing 匹配条件与旧 `servers/vnext` 形态，继续随表单/原生校验需要展开 | [design/config-spec.md](./design/config-spec.md) §3 |
| OQ-14 | 诊断日志轮转参数（3 份 × 1 MB）是否合适 | 评估 | 低优先；M6 走查后确认 | [architecture.md](./architecture.md) §7.4 |
| OQ-15 | 回收站保留策略（最近 50 份 / 90 天）是否合适 | 评估 | 2026-12-07 M5 服务层已按「份」实现：配置+meta 同组计数，启动时清理，支持清空；数值是否合适待 M6 界面走查后确认 | [design/storage.md](./design/storage.md) §3.3 |
| OQ-16 | 导出覆盖时 `.bak` 只保留一份是否够用 | 评估 | 2026-12-07 M5 已按单份 `.bak` 实现并测试；是否满足恢复需求待 M6 导出流程走查后确认 | [design/storage.md](./design/storage.md) §3.1 |
| OQ-18 | M0.5 遗留实现债务何时清偿 | 评估 | 剩余项按模块清偿：③ 已在 M6 解决：入站/出站快照均按条目指针保存，排序后可还原；④ 已解决：入站端口输入保留 PortList 字符串/区间；⑤ `users`/`clients`/`accounts` 的专用列表控件已在 M7 收尾补齐；`vnext`/`servers` 等旧形态仍以完整 settings JSON 编辑，可按需迁移（CB-22 / ADR-0008）；⑥ 已解决：设置页可编辑路径并重新探测；⑦ 已解决：配置列表与导入对话框已接入，启动参数导入仍不自动入库；⑧ M2 已验证官方与手工样本的注释往返，剩余限制是空行不保证、写回缩进规范化，若用户反馈再评估 | [roadmap.md](./roadmap.md) M0.5 结论 |
| OQ-19 | 内部 handler 与 DNS 标签引用如何完整建模 | 核实 | M3 已把 `api.tag`、`dns.tag`、`reverse.bridges/portals[].tag` 纳入可路由目标；但官方样本存在引用未声明 `api` 段的情况（如 VLESS-gRPC-REALITY client），当前对 `api` 内置名放行，交由原生校验。`dns.servers[].tag` 是 DNS 客户端发起查询时使用的 inbound 标签，可被 routing.inboundTag 匹配（`app/dns/dns.go:143-146,224-226`），M3 已纳入；`reference.dangling_dns_tag` 的「无引用 info」仍待实现 | [design/validation.md](./design/validation.md) §4.4 |
| OQ-20 | DNS 单栈 queryStrategy 的组合校验是否需要 | 核实 | `app/dns/dns.go:148-151` 在所有 server 的策略都只启用 IPv4 或都只启用 IPv6 时返回 `no QueryStrategy available`。M3 只校验未知策略的回退 warning，不推断多 server 组合；后续结合 `dns.queryStrategy` 顶层继承与 `queryStrategy` 别名补规则 | [design/validation.md](./design/validation.md) §4.2 |
| OQ-25 | 声明表 `Source` 出处的精度与语义分层 | 核实 | 2026-12-08 验收评审发现：196 条出处中 166 条首行命中上游 `json` tag、7 条行号偏移 1~3 行、14 条指向段结构体或 `Build()` 约束逻辑而非键定义行、9 条无行号；另有 17 个协议分派槽位无出处（非 JSON 键）。建议：加一条出处守护测试（断言引用行含该字段 `json` tag），并把「键名出处」与「约束出处」分开 | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-01~D-03 |
| OQ-26 | M3「每个错误码有正反例」的口径 | 评估 | 2026-12-08 验收评审发现：error 级码有逐码正反例 + 合法样本聚合反例；warning / info 级的 `field.enum_fallback`、`semantic.duplicate_tag`、`semantic.target_conflict`、`reference.unknown_*`、`version.binary_mismatch`、`structure.duplicate_key(_ci)` 只见触发侧。二选一：补反例，或改写退出条件表述 | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-04 |
| OQ-27 | 文档事实漂移清理（4 处） | 核实 | 2026-12-08 验收评审发现：① architecture.md §1.1 第 28 行仍写「界面测试工具待定（OQ-17）」，与同节第 19 行及 tui.md / test.md 矛盾；② test.md §9.2 的 2026-12-07 快照 `tui` 58.5% 与实测 58.6% 不符；③ roadmap M2 退出条件、spec N-1、intent S2 写「98 个样本往返通过」，实为 96 个可解析 + 2 个上游无效；④ architecture.md §1.1 把 `bubbles/v2` 列为运行时依赖，实际仅经 huh 间接引入（`go.mod` 为 indirect） | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-05、D-06 |
| OQ-28 | 后续里程碑是否恢复「进入前写详细计划」 | 决策 | 2026-12-08 验收评审发现：M2~M7 在无逐里程碑详细计划的情况下推进，且当时的验收结论写入临时计划目录后按规则删除，一度不可复核。建议：后续里程碑恢复「进入前写计划、退出条件编号化、完成后逐条附证据」 | [reviews/2026-12-08-m0-m7-acceptance.md](./reviews/2026-12-08-m0-m7-acceptance.md) D-07 |

## 3. 维护规则

- 新增开放问题时先在此登记并分配 ID，再在相关文档中引用该 ID；不要在文档里写「待定」而不登记。
- 关闭问题时必须写结论与日期，并同步更新引用它的文档（去掉「待」字样）。
- 属于**里程碑工作项**的核实清单（如字段级规范）不在此展开，只登记一条指向清单所在文档的条目，避免两处维护。
