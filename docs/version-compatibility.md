# 版本兼容性策略

> 本文是版本相关规则的**唯一出处**。
> 决策与取舍见 [ADR-0003](./adr/0003-single-version-alignment.md)；落地实现见 [validation.md](./design/validation.md) §4.5、[xray-integration.md](./design/xray-integration.md) §3.2。

## 1. 对齐版本

```go
const AlignedVersion = "26.12.22"
```

来源与提交号见 [reference.md](./reference.md)。当前的模型、校验规则、规范清单只对应这一个版本（2026-12-24 由 26.11.9 升级；历史对照快照仍为 26.11.9 与 26.10.31）。

## 2. 探测

- 命令：`xray version`，取 stdout **首行**，正则 `^Xray (\d+)\.(\d+)\.(\d+)`。
- 探测失败（未配置、路径无效、输出无法解析）视为**版本未知**，不产生版本类 Issue；可用性问题由 `xray.unavailable` 报告。

## 3. 版本不一致时的行为

| 方面 | 行为 |
|---|---|
| 提示 | `version.binary_mismatch`（info）：「本工具的字段规则按 26.12.22 整理，当前二进制为 x.y.z」 |
| 字段校验 `field.*` | error **降级为 warning**，并置 `Downgraded=true` |
| 语义校验 `semantic.*` | error **降级为 warning**，并置 `Downgraded=true` |
| 结构校验 `structure.*` | 不降级 |
| 引用校验 `reference.*` | 不降级 |
| 原生校验 `xray.*` | 不降级 |
| 导出 | 降级后不存在 error，**不阻止导出** |
| 未知字段 | 一律保留（与版本无关的底线） |

**为什么只降级字段与语义**：这两类规则来自本工具按 26.12.22 整理的声明表，版本不匹配时最可能误报；而结构（键是否存在、形状是否对）与引用（标签是否对得上）不依赖本工具的字段规则，原生校验更是 Xray 自己的判定。

**为什么必须降级**：导出默认被 error 阻止（spec CM-4）。若不降级，使用其他版本的用户会遇到「工具报了一个不存在的错、同时又导不出配置」的死局。

## 4. 字段级版本元数据

`FieldSpec.Since` / `Until` 已启用，边界语义为 **[Since, Until)**：`Since` 含、`Until` 不含；任一端为空表示未知，不产生该端告警。

- 执行时机：`Engine.Validate` 在生成整体版本提示后调用 `unsupportedFieldRules`；仅当 `DetectedVersion` 非空且可解析为 `x.y.z` 时执行。`ValidateLocal` 与版本探测失败不触发，与整体版本提示一致。
- 触发范围：仅 `Verified=true` 的 typed 字段，且配置中显式写出、值非 `null`；字段不存在或显式 `null` 不告警。Raw / 透传子结构不建版本映射，仍由原生校验兜底。
- 输出：`version.unsupported_field`（warning），来源 `version`，路径由 `domain.Cursor` 精确到字段；warning 不阻止导出，也不参与降级。
- 版本比较按三段十进制数值逐段进行；版本串或边界无法解析时跳过该字段，不猜测。

当前边界只登记两份快照可确证的事实：

| 字段 | 边界 | 依据 |
|---|---|---|
| `VLESSOutboundSpec.multiplex` | `Since: "26.11.9"` | 26.10.31 的 `VLessOutboundConfig` 无 `multiplex` 键；26.11.9 新增 |
| `VMessOutboundSpec.multiplex` | `Since: "26.11.9"` | 26.10.31 的 `VMessOutboundConfig` 无 `multiplex` 键；26.11.9 新增 |
| `FreedomSpec.firewall` | `Since: "26.11.9"` | 26.10.31 仅有 `finalRules`；26.11.9 新增 `firewall` |

明确不标边界：`freedom.noise`（26.10.31 的 `Build()` 已报移除，不能算 26.11.9 移除）、出站 `mux` 与 `freedom.proxyProtocol`（26.11.9 仍接受，仅废弃/忽略）、`vnext` / `servers` 旧形态（由 CB-22 迁移与原生校验处理）、`tun.guid` 与 `finalmask` 子键（透传 / Raw）。两份快照之外的历史不臆测，未知即留空。

这是字段级提示，不是多版本对齐模型：`AlignedVersion` 不变，升级对齐版本时按 §5 逐字段更新 `Since` / `Until`，无需修改声明表结构。

## 5. 升级对齐版本的流程

1. 把 `reference/Xray-core` 更新到目标 tag，把提交号写进 [reference.md](./reference.md)。
2. 若启用了 `tools/specgen`（[ADR-0007](./adr/0007-specgen-dev-tool.md)），跑差异报告，列出新增/删除/改名的键。
3. 逐段复核 [config-spec.md](./design/config-spec.md) §2 的已核实清单与 §3 的待核实项。
4. 更新声明表的 `Source` / `Verified` / `Since` / `Until`。
5. 跑全量往返测试与校验测试（`go test ./...`）。
6. 更新 `AlignedVersion` 常量与本文。

首版不提供自动化迁移工具。

## 6. 与其他文档的关系

| 文档 | 关系 |
|---|---|
| [ADR-0003](./adr/0003-single-version-alignment.md) | 决策与备选方案 |
| [config-spec.md](./design/config-spec.md) §5 | 指向本文 |
| [validation.md](./design/validation.md) §4.5 | 降级规则的实现 |
| [xray-integration.md](./design/xray-integration.md) §3.2 | 版本探测 |
| [architecture.md](./architecture.md) §7.2 | 指向本文 |
