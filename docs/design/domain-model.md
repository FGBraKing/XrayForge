# 详细设计：配置领域模型

> 上位文档：[architecture.md](../architecture.md)。决策依据：[ADR-0002](../adr/0002-typed-model-with-extension.md)、[ADR-0006](../adr/0006-field-spec-single-source.md)。
> 编解码与值树见 [serialization.md](./serialization.md)；字段规范见 [config-spec.md](./config-spec.md)。

## 1. 目标

1. 已知字段强类型，可供表单与校验直接使用。
2. 未知字段、未知协议、未支持段原样保留（N-4）。
3. 区分「未写」「`null`」「空值」（N-2）。
4. 数组顺序与对象键顺序不变（N-1）。
5. 模型不依赖 JSON 文本格式（N-8）：`domain` 只依赖 `jsonx` 的**数据模型**，不调用其文本编解码。

## 2. 三态：`Optional[T]`

```go
// Optional 表示一个 JSON 键的三种状态。
type Optional[T any] struct {
    state optState // unset / null / set
    value T
}

func (o Optional[T]) IsSet() bool        // 键存在（含 null）
func (o Optional[T]) IsNull() bool
func (o Optional[T]) Value() (T, bool)   // set 时返回 (值, true)
func (o *Optional[T]) Set(v T)
func (o *Optional[T]) SetNull()
func (o *Optional[T]) Unset()
```

| 状态 | 内存 | 导出 |
|---|---|---|
| 键不存在 | `unset` | 不写出该键 |
| 键为 `null` | `null` | `"key": null` |
| 键为空数组 / 空对象 / 空串 | `set`（值为 `[]` / `{}` / `""`） | 原样写出 |

导入时不做任何归一化：Xray 怎么写，模型就怎么存。这是 N-3「不臆造默认值」的实现方式——模型不替 Xray 补默认值，界面显示的「默认值」只是从声明表读出的提示文字。

> 修订说明：原方案用 `UNSET` 哨兵对象 + `None` 表达三态，在 Go 里用泛型 `Optional[T]` 更安全（不会误把哨兵当值使用）。

## 3. 声明表

结构体**不带 `json` tag**，键名与约束全部在声明表里（[ADR-0006](../adr/0006-field-spec-single-source.md)）。

```go
type Inbound struct {
    base                       // extra、键顺序、注释
    Listen   Optional[string]
    Port     Optional[PortList]
    Protocol string
    Settings Settings
    Stream   Optional[*StreamSettings]
    Tag      Optional[string]
    Sniffing Optional[*Sniffing]
}

var inboundSpec = MustRegister[Inbound]("Inbound", []FieldSpec{
    {Name: "listen",         GoName: "Listen"},
    {Name: "port",           GoName: "Port"},
    {Name: "protocol",       GoName: "Protocol", Required: true},
    {Name: "settings",       GoName: "Settings", Shape: ShapeProtocolSettings},
    {Name: "streamSettings", GoName: "Stream"},
    {Name: "tag",            GoName: "Tag"},
    {Name: "sniffing",       GoName: "Sniffing"},
})
```

### 3.1 `FieldSpec`

| 属性 | 含义 | 来源 |
|---|---|---|
| `Name` | JSON 键名（规范拼写） | 源码 `json:"..."` 标签 |
| `GoName` | 结构体字段名 | 手写，由注册时反射校验 |
| `Shape` | 结构形状：标量 / 对象 / 列表 / 协议 settings / 透传 | 设计约定 |
| `Required` | 是否必填 | 源码 Build 逻辑，规范整理时核实 |
| `Enum` / `Min` / `Max` / `Pattern` | 取值约束 | 规范整理时核实 |
| `Value` | 标量值的形态（`ValueShape`：端口 / 端口列表 / IP / 域名 / 十六进制 / base64 / 时长 / 监听地址 …），空串表示不做形态校验 | 规范整理时核实 |
| `Exclusive` | 与本字段互斥的同层键名；两键同时存在即冲突，界面提示而不自动清空 | 规范整理时核实（须对应上游硬报错） |
| `Condition` | 条件依赖（见 §3.2） | 规范整理时核实 |
| `Secret` | 是否凭据字段 | 规范整理时核实 |
| `Since` / `Until` | 版本范围，首版留空 | — |
| `Kind` | `FieldKindJSON`（默认）为 JSON 键；`FieldKindDispatch` 为协议分派槽位（非 JSON 键，不出处守护） | 设计约定 |
| `Source` | 键名出处，如 `infra/conf/xray.go:454`，必须指向含 `json:"..."` tag 的行 | 规范整理时填写，由 `internal/domain/source_test.go` 守护 |
| `ConstraintSource` | 约束出处，如 `infra/conf/vless.go:66-70；proxy/vless/account.pb.go:80`，可指向 `Build()` / 结构体定义；只校验文件存在且行号有效 | 规范整理时填写 |
| `Verified` | 是否已核实 | 规范整理时填写 |

**约束只在 `Verified=true` 时参与校验。** 未核实的字段可以编辑、可以往返，但不产生「必填缺失」「取值非法」类的错误——避免把猜测当成规则。

`Value` 形态规则与 `Exclusive` 互斥声明登记在已核实字段上（无未核实字段携带它们）。它们由 `FieldSpec.Rule()` 汇总成统一的 `ValueRule`，编辑层输入即校验与 `validation` 层规则校验共用 `domain.ValidateValue` 这一处实现，见 [validation.md](./validation.md) §4.2。

### 3.2 条件依赖

```go
type Condition struct {
    When    string   // 依赖字段的 Name
    Is      []string // 允许取值；为空表示「存在即可」
    Require []string // 条件满足时必须存在的字段
    Forbid  []string // 条件满足时不得存在的字段
    Source  string
}
```

条件依赖与其它约束放在同一张表里，理由是它们与字段是同一份事实，分两处必然漂移（修订说明：原方案把条件依赖单独放在 `validation/field.py`）。

### 3.3 注册与一致性

`MustRegister[T]` 在包初始化时反射校验：

- 每个 `GoName` 必须存在于 `T` 上，且类型受编解码层支持；
- `T` 的每个导出字段必须在声明表里出现。

不一致属于编码错误，初始化期 panic 是有意的，但**必须由测试在 CI 覆盖**，避免到运行时才暴露。

## 4. 未知键与结构不符

```go
type RawField struct {
    Key      string        // 原始拼写
    Value    jsonx.Value
    Comments jsonx.Comments
    Invalid  bool          // true：这是已知键，但值与声明的形状不符
}

type base struct {
    extra []RawField
    order []string   // 导入时的键顺序（原始拼写），导出时按此顺序写出
}
```

- **未知键**进 `extra`，按导入顺序保存，不做类型转换。
- **结构不符的已知键**（例如 `inbounds` 写成了对象）也进 `extra`，并标记 `Invalid=true`，由结构校验报 `structure.type_mismatch`。导出时原样写回。
  > 修订说明：原方案为此单设 `invalid_raw` 槽位。改为复用 `extra` 后少一种存储形态，且天然保证不丢数据。
- **键顺序**记录在 `order` 里：导出时先按导入顺序写出仍然存在的键，再按声明表顺序追加新增的已知字段，最后追加新增的未知键。这样「导入后未修改即导出」的差异只剩缩进与空白。

## 5. 节点种类

| 种类 | 适用 | 行为 |
|---|---|---|
| **已知结构** | 已整理规范的段与协议 | 强类型字段；表单可编辑；`Verified` 的约束生效 |
| **透传结构** | 知道键名与类型骨架，但未整理字段级规范（如未支持协议的 `settings`） | 与已知结构同一套机制，全部字段 `Verified=false`、值类型为 `jsonx.Value`；TUI 只读展示，提示「未支持（原样保留）」 |

完全不认识的键、以及已移除的顶层段（`transport`、`reverse`），进 `extra`。

对应 Xray 源码：入站/出站的 `settings` 在 Xray 中本身就是 `*json.RawMessage` **[已核实 `infra/conf/xray.go`]**，内部结构由协议名决定。模型采用同样的结构（§6）。

> 修订说明：原方案有三种节点（已知 / 透传 / 原样保留）。合并为两种后，透传结构不再需要独立机制，编解码、TUI、校验各少一条分支。

## 6. 协议 settings 分派

```go
type Settings interface{ isSettings() }

// 未支持协议：原样保留
type PassthroughSettings struct {
    base
    Raw jsonx.Value
}

// 注册表：协议名 → settings 的具体类型
func SettingsTypeFor(protocol string) (reflect.Type, bool)
```

- 已知协议：`settings` 解码为对应结构体（入站与出站各一张注册表）。
- 未支持但 26.12.22 存在的协议（`wireguard`、`hysteria`、`masque`、`tun` 等）：解码为 `PassthroughSettings`，不报错，TUI 标「未支持」。
- 完全不存在的协议名：`structure.unknown_protocol`（error），`settings` 仍按透传保留。

**切换协议时的规则**（表单行为）：若新协议有已知类型且旧值可无损转换则转换；否则旧值转为 `PassthroughSettings` 并提示「原 settings 已按原样保留，未做转换」。任何情况下都不丢数据。

## 7. 路径由遍历计算

节点上**不存**路径。`validation` 与 TUI 跳转共用一个游标：

```go
type Cursor struct{ /* 路径片段栈 */ }

func (c *Cursor) Field(name string) *Cursor
func (c *Cursor) Index(i int) *Cursor
func (c *Cursor) String() string // "outbounds[2].settings.vnext[0].address"
```

`Issue.Path` 由遍历产生。好处是 `domain` 保持纯净，也省掉「节点移动后由父对象重算路径」这个易错环节（修订说明：原方案把 `path` 存在节点上并由编解码层维护，与「`domain` 不依赖 `serialization`」冲突）。

## 8. 通用值类型

| 类型 | JSON 形态 | 说明 |
|---|---|---|
| `PortList` | 整数、`"a-b"` 字符串，或两者的数组 | Xray `PortList`，形态见 M1-6 |
| `Address` | 字符串 | 可为 IP、域名、`localhost`，**也可以是 Unix socket 路径**（官方示例中出现 `/dev/shm/Xray-VLESS-gRPC.socket,0666`）；不做形态假设 |
| `StringList` | 字符串或字符串数组 | Xray 多个字段接受两种形态（见 M1-6） |
| `Duration` | 整数或带单位字符串 | 用于 policy 等（见 M1-6） |

原则：解析时**保留原始形态**。`"port": "1080"` 不会在导出时变成 `1080`。每个通用值类型同时保存「原始 `jsonx.Value`」和「解析后的视图」：校验和表单用视图，导出用原始值。

## 9. 模型清单

### 9.1 顶层 `Config`

| 字段 | 模型种类 | 出处 |
|---|---|---|
| `log` | 已知结构 | [已核实] |
| `api` | 透传 → 规范整理后转已知 | [已核实存在] |
| `inbounds` | `[]Inbound` | [已核实] |
| `outbounds` | `[]Outbound` | [已核实] |
| `routing` | 已知结构 | [已核实] |
| `dns` | 已知结构 | [已核实] |
| `policy` | 已知结构 | [已核实] |
| `stats` | 透传 → 规范整理后转已知 | [已核实存在] |
| `reverse` | 进 `extra`（标记为已移除段），并触发错误级提示 | [已核实：已移除，`infra/conf/xray.go:663`] |
| `transport` | 进 `extra`（标记为已移除段），并触发错误级提示 | [已核实：已移除，`infra/conf/xray.go:716`] |
| `env`、`metrics`、`fakeDns`、`observatory`、`burstObservatory`、`version`、`geodata` | 进 `extra` | [已核实存在] |

`extra` 中的已知顶层段在 TUI 总览里单独列出名称并标「未支持（原样保留）」，不与真正未知的键混在一起；已移除段单独标「已移除，会导致 Xray 启动失败」。

### 9.2 入站 / 出站条目

入站：`listen`、`port`、`protocol`、`settings`、`streamSettings`、`tag`、`sniffing` **[已核实]**。
出站：`protocol`、`settings`、`sendThrough`、`tag`、`streamSettings`、`proxySettings`、`mux`、`targetStrategy` **[已核实]**。

协议清单见 [config-spec.md](./config-spec.md) §2。

### 9.3 引用索引（`domain/refs.go`）

提供只读查询，供 `validation.reference` 和 TUI 的标签选择器共用：

- `InboundTags()`、`OutboundTags()`：按出现顺序列出所有标签。
- `DuplicateTags()`：重复的标签及其位置。
- `ReferencesTo(tag)`：反向查找哪些规则引用了某标签（删除出站前提示影响范围）。

是否允许无标签入站/出站、重复标签是否报错（见 M1-8），以 Xray 的 `Build()` 逻辑为准。

## 10. 不变式

以下不变式由测试守护（2026-12-09 B4 复核，逐条给出证据）：

1. 对任意可导入配置：`decode(encode(decode(text)))` 与 `decode(text)` 深度相等（含注释、键顺序、键拼写、数字字面量、空白行）。证据：`TestEmbeddedExamplesCodecRoundTrip`（98 个官方 `.jsonc` 样本）、`TestRoundTripPreservesCommentsAndOrder`、`TestRoundTripPreservesBlankLinesAndIndent`（4 空格缩进 + 注释前后空行 + 数组元素空行逐字节往返）、`TestEqualDetectsBlankLineLoss` / `TestEqualDetectsArrayBlankLineLoss`（空行纳入 `Equal`，`IndentWidth` 不纳入）。
2. `encode` 输出中不存在状态为 `unset` 的键。证据：`TestInvariantUnsetKeysNotWrittenAndNullPreserved`、`TestInvariantExplicitNullForKnownObjectPointers`。
3. 任意数组在往返后元素顺序与内容一致；任意对象的键顺序一致。证据：`TestInvariantArrayOrderAndUnknownExtra`。
4. `extra` 中的内容（含 `Invalid` 标记）往返后深度相等。证据：`TestInvariantInvalidRawSurvives`、`TestInvariantInvalidUserArraySurvives`。
5. `domain` 不 import `serialization`、`validation`、`xray`、`storage`、`app`、`tui`。证据：`TestDependencyRules`（`internal/arch/arch_test.go`）。
6. 声明表与结构体双向一致（§3.3）。证据：`TestInvariantSpecCoversAllRegisteredStructs`、`TestMustRegisterAcceptsConsistentSpec` / `TestMustRegisterRejectsMissingGoField` / `TestMustRegisterRejectsUnregisteredExportedField`。
