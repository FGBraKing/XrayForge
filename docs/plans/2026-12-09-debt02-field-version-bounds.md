# DEBT-02 字段级 since/until 版本边界计划

> **临时实施计划**，不属于正式文档体系；任何正式文档不得引用本文件。
> DEBT-02 偿还后删除本文件，结论回写 [../debt.md](../debt.md)、[../version-compatibility.md](../version-compatibility.md) §4、[../design/validation.md](../design/validation.md) §3/§4.5、[../reference.md](../reference.md)、[../roadmap.md](../roadmap.md) §2。
> 触发依据：DEBT-02「引入第二个对齐版本（`AlignedVersion` 不再是唯一对齐目标）时启动字段级 `since`/`until` 规则」已满足——本地同时存在 **26.10.31** 与 **26.11.9** 两份源码快照，可对可确证字段建立版本边界。

## 1. 目标与范围

- 实现 `FieldSpec.Since` / `FieldSpec.Until` 的读取与 `version.unsupported_field`（warning）告警，补齐「零赋值零读取」。
- 用两份快照的**可确证差异**填充边界；不推测两份快照之外的历史，未知即留空。
- 只覆盖声明表中 `Verified=true` 的 typed 字段；未展开的 Raw / 透传子结构继续由原生校验兜底。
- 不改变 `AlignedVersion = "26.11.9"`，不改变版本不一致时的降级规则。

## 2. 已确认决策

| # | 决策项 | 结论 |
|---|---|---|
| D1 | 处置方向 | 实现机制 + 证据边界；不升级为多版本对齐模型 |
| D2 | 边界语义 | `Since` 含、`Until` 不含：字段在 `[Since, Until)` 内被支持 |
| D3 | 覆盖范围 | 仅声明表 `Verified` 字段；Raw / 透传不建版本映射 |
| D4 | 参考资料 | 不硬编码源码目录；以「出处所属版本」为准，目录名不作为契约 |

## 3. 设计要点

### 3.1 边界语义

- `Since` = 最早支持的 Xray-core 版本（含）。为空表示未知下界，不告警。
- `Until` = 第一个不再支持的版本（不含）。为空表示未知上界，不告警。
- 例：`Since: "26.11.9"` 表示 26.11.9 起才被识别；`Until: "26.11.9"` 表示从 26.11.9 起不再支持。
- 两份快照只能证明「26.11.9 新增」或「26.11.9 移除」；更早引入的字段保持两端为空，不臆测。

### 3.2 规则执行位置

- 新增 `internal/validation/version.go`，与版本校验同属管线第 ⑤ 级。
- `Engine.Validate` 在生成 `version.binary_mismatch` 后调用 `unsupportedFieldRules(cfg, opts.DetectedVersion)`。
- 仅当 `DetectedVersion != ""` 时执行；`ValidateLocal`（`DetectedVersion` 为空）不触发，与现有版本提示一致。
- 遍历复用 `walkKnownStructs`；对每个 `Verified` 且 `Since`/`Until` 非空、字段存在且非 `null` 的字段生成：

| 条件 | 输出 |
|---|---|
| `detected < Since` | `version.unsupported_field`（warning），消息「字段自 `Since` 起才被支持，当前二进制为 `detected`」，建议升级或删除该字段 |
| `detected >= Until` | `version.unsupported_field`（warning），消息「字段自 `Until` 起不再被支持，当前二进制为 `detected`」，建议改用替代字段或降级二进制 |

- `Source = SourceVersion`，`Path` 用 `domain.Cursor` 精确到字段；warning 不阻止导出，不参与降级。

### 3.3 版本比较

- 解析严格的 `x.y.z`（三段十进制），逐段数值比较；解析失败则跳过该字段，不猜测。
- 支持 `Since`/`Until` 与 `DetectedVersion` 任一为空的分支；比较逻辑抽成纯函数，便于单测。

### 3.4 边界数据（仅列可确证项）

| 声明表字段 | 边界 | 证据 |
|---|---|---|
| `VLESSOutboundSpec.multiplex` | `Since: "26.11.9"` | 26.10.31 的 `VLessOutboundConfig` 无 `multiplex` 键；26.11.9 新增 `MultiplexConfig json:"multiplex"` |
| `VMessOutboundSpec.multiplex` | `Since: "26.11.9"` | 26.10.31 的 `VMessOutboundConfig` 无 `multiplex` 键；26.11.9 新增 |
| `FreedomSpec.firewall` | `Since: "26.11.9"` | 26.10.31 仅有 `finalRules`；26.11.9 新增 `Firewall []*FreedomFirewallConfig json:"firewall"` |

明确**不标**：

- `freedom.noise`：26.10.31 的 `Build()` 已返回 removed，不能标为 26.11.9 移除。
- 出站 `mux`、`freedom.proxyProtocol`：26.11.9 仍被接受（仅废弃/忽略/告警），不属于「不支持」。
- `vnext` / `servers` 旧形态：不在声明表，由 CB-22 迁移与原生校验处理。
- `tun.guid`、`finalmask` 子键：`tun` 走透传，`finalmask` 为 Raw，不建 FieldSpec 版本映射。

### 3.5 出处与参考资料

- `reference/` 下按版本存放快照，目录名不作为契约。出处守护改为扫描 `reference/` 子目录、读取各快照 `core/core.go` 的 `Version_x/y/z` 得到版本，再按 `26.11.9` 选择快照解析 `Source`；找不到对应版本则保持 skip。
- 文档只登记「哪个版本、哪类事实」，不写死目录路径；历史 ADR / 评审中的旧路径表述保留为历史，不批量改写。

## 4. 变更清单

### 4.1 生产代码

| 文件 | 改动 |
|---|---|
| `internal/validation/version.go`（新增） | 版本解析/比较、`versionBoundIssue` 纯函数、`unsupportedFieldRules` 遍历 |
| `internal/validation/engine.go` | `Validate` 接入 `unsupportedFieldRules`（第 ⑤ 级内） |
| `internal/domain/settings.go` | 三处 `FieldSpec` 增加 `Since: "26.11.9"`（§3.4） |

### 4.2 测试

| 文件 | 改动 |
|---|---|
| `internal/validation/version_test.go`（新增） | `TestVersionCompareParsesAndOrders`、`TestVersionBoundIssueHasBothExamples`、`TestVersionUnsupportedFieldHasBothExamples` |
| `internal/validation/coverage_test.go` | `codeExamples` 增加 `version.unsupported_field`；实现码数量门槛 26 → 27 |
| `internal/domain/source_test.go` | `TestSourceProvenance` 改为按版本发现快照根，去掉对固定目录名的依赖 |

### 4.3 文档同步

| 文件 | 改动 |
|---|---|
| `docs/debt.md` | DEBT-02 状态改「已偿还」，补日期与证据；触发条件写明已满足 |
| `docs/version-compatibility.md` §4 | 改写为已实现的 `Since`/`Until` 语义、执行时机、边界数据与后续升级流程 |
| `docs/design/validation.md` §3/§4.5 | 移除「首版不会触发」例外表；补 `version.unsupported_field` 行为与降级无关说明 |
| `docs/spec.md` V-5 注 | 改为已按字段边界生成版本规则 |
| `docs/reference.md` §1/§3 | 按版本登记 26.11.9 与 26.10.31 快照；出处以版本为锚，不写死目录名 |
| `docs/design/config-spec.md` §1/§5 | 出处写法改为「相对对应版本快照」；补版本边界入口 |
| `docs/development/workflow.md` §6、`docs/development/doc-rules.md` §2、`AGENTS.md` | `reference/Xray-core` 表述改为「对应版本的源码快照」 |
| `docs/roadmap.md` §2 | 增加 DEBT-02 偿还行与退出条件证据 |
| `docs/oq.md` OQ-21 ④ | 补「偿还条件已触发并完成」的修订说明，不重开 OQ |
| `docs/adr/0003-single-version-alignment.md` | 追加带日期的修订说明：保留 `since/until` 位的前提已用于检测到的其他二进制；决策本身不变 |
| `CHANGELOG.md` 未发布 | 记录新增 `version.unsupported_field` 告警这一用户可见变化 |

## 5. 退出条件（编号）

- **C1** 三处 `Since` 边界落地，`unsupportedFieldRules` 在 `DetectedVersion` 非空时按语义触发，`ValidateLocal` 与未知版本不触发。
- **C2** `version.unsupported_field` 有触发/不触发正反例；`TestVersionCompareParsesAndOrders` 覆盖解析与排序边界。
- **C3** `coverage_test.go` 的实现码目录守护通过，数量门槛更新为 27；`TestErrorCodeCatalogMatchesImplementation` 通过。
- **C4** `TestSourceProvenance` 在无固定目录名假设下真实执行（不再因路径不存在而 skip），覆盖数与改造前一致。
- **C5** 全量门禁通过（§7）。
- **C6** §4.3 文档全部同步；`debt.md` DEBT-02 转「已偿还」；本计划删除。
- **C7** `roadmap.md` §2 记录证据（测试函数名 + 命令结果）。

## 6. 测试矩阵

| 场景 | 输入 | 期望 |
|---|---|---|
| 旧二进制 + 新增字段 | 26.10.31 检测版本；freedom `firewall` / vless `multiplex` / vmess `multiplex` | 每处一条 `version.unsupported_field` warning |
| 对齐版本 | 26.11.9 检测版本；同上配置 | 无 `version.unsupported_field` |
| 版本未知 | `DetectedVersion == ""` | 无 `version.unsupported_field` |
| Until 分支 | 纯函数构造 `Until: "26.11.9"`，检测 26.11.9 | 触发一条 |
| 版本解析失败 | 非法版本串 | 不触发、不 panic |
| 字段不存在 | 旧版本检测但配置未写该字段 | 不触发 |
| 显式 null | 字段存在但值为 `null` | 不触发 |

## 7. 全量门禁

```bash
go build ./...
go vet ./...
gofmt -l internal cmd                 # 必须无输出
golangci-lint fmt --diff              # 必须无差异
golangci-lint run                     # 以当次实测输出为准
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...
```

本地验证为唯一门禁（DEBT-06 已关闭）；不接入远端 CI，不自动 push。

## 8. 不做的事

- 不引入多版本对齐模型，不建立完整字段历史库，不修改 `AlignedVersion`。
- 不为 Raw / 透传子结构建版本映射，不改无损契约与存储格式。
- 不把废弃但仍接受的字段（`mux`、`proxyProtocol`）当作「不支持」。
- 不批量改写历史 ADR / 评审中的旧路径表述；只同步仍在生效的规范文档。
- 不把未知历史臆测成 `Since`/`Until`。

## 9. 风险与回滚

- **误报风险**：版本比较/边界写错会让对齐版本也告警。对策：纯函数单测 + 对齐版本反例。
- **路径契约风险**：出处守护改造若发现多个同版本快照，按「先命中即用」并记录日志；找不到则保持 skip，不让测试误失败。
- **回滚**：改动集中在 `version.go`、`engine.go` 的三行接入与三处 `Since` 常量；回滚只需移除调用与常量，文档按 C6 反向同步。
