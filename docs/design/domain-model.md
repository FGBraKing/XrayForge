# 详细设计：配置领域模型与序列化

> 上位文档：[architecture.md](../architecture.md)。决策依据：[ADR-0002](../adr/0002-typed-model-with-extension.md)。

## 1. 目标

1. 已知字段强类型，可供表单与校验直接使用。
2. 未知字段、未知协议、未支持段原样保留（N-4）。
3. 区分「未写」「`null`」「空值」（N-2）。
4. 数组顺序不变（N-1）。
5. 模型不依赖 JSON 文本格式。

## 2. 核心机制

### 2.1 缺失标记 `UNSET`

```python
UNSET = object()  # 表示「该键在配置中不存在」
```

| 状态 | 内存表示 | 导出结果 |
|---|---|---|
| 键不存在 | `UNSET` | 不写出该键 |
| 键为 `null` | `None` | `"key": null` |
| 键为空数组 / 空对象 / 空串 | `[]` / `{}` / `""` | 原样写出 |

导入时不做任何归一化：Xray 怎么写，模型就怎么存。这是 N-3「不臆造默认值」的实现方式——模型不替 Xray 补默认值，界面显示的「默认值」只是从字段元数据读出的提示文字。

### 2.2 字段声明

每个配置对象是 `ConfigObject` 的子类，用类属性声明字段：

```python
class Inbound(ConfigObject):
    listen: Annotated[str | None, Field("listen")]
    port: Annotated[PortRange, Field("port")]
    protocol: Annotated[str, Field("protocol")]
    settings: Annotated[Settings, Field("settings", kind="protocol-settings")]
    stream_settings: Annotated[StreamSettings, Field("streamSettings")]
    tag: Annotated[str, Field("tag")]
    sniffing: Annotated[Sniffing, Field("sniffing")]
```

`Field` 元数据字段：

| 属性 | 含义 | 来源 |
|---|---|---|
| `name` | JSON 键名 | 源码 `json:"..."` 标签 |
| `kind` | 结构种类（见 §3） | 设计约定 |
| `required` | 是否必填 | 源码 Build/构造逻辑，M1 核实 |
| `enum` / `min` / `max` / `pattern` | 取值约束 | M1 核实 |
| `secret` | 是否凭据字段 | M1 核实 |
| `since` / `until` | 版本范围，首版留空 | — |
| `source` | 出处，如 `infra/conf/xray.go:111` | M1 填写 |
| `verified` | 是否已核实 | M1 填写 |

约束：`required`、`enum` 等属性只在 `verified=True` 时参与校验；未核实的字段可以编辑、可以往返，但不产生「必填缺失」「取值非法」类的错误——避免把猜测当成规则。

### 2.3 未知字段 `extra`

每个 `ConfigObject` 实例带 `extra: dict[str, JsonValue]`，按原顺序保存本次解析中不认识的键。

- 写回时 `extra` 的键排在已知字段之后。这会改变键在对象内的先后顺序，但 JSON 对象键顺序对 Xray 无语义影响。
- `extra` 中的值原样保存，不做类型转换。

**顺序的边界**：数组的顺序严格保持；对象的键顺序在「已知字段内部」保持，已知与未知字段之间的相对顺序不保证。spec 的 N-1 只要求数组顺序，这是有意的放宽。

### 2.4 位置信息

解析时给每个节点记录 `path`（如 `outbounds[2].settings.vnext[0]`），用于校验定位和 TUI 跳转。路径由 `serialization.codec` 在解析时赋值，节点移动后由父对象重算。

## 3. 三种节点

| 种类 | 适用 | 行为 |
|---|---|---|
| **已知结构** | 已整理规范的段与协议 | 强类型字段；表单可编辑；校验生效 |
| **透传结构** | 知道键名与类型骨架，但未整理字段级规范（如 `reverse`、未支持协议的 `settings`） | 已知的一层键保持类型，内部原样保留；TUI 只读展示，提示「未支持（原样保留）」 |
| **原样保留** | 完全不认识的键、顶层已移除的 `transport` | 进入 `extra`；TUI 显示为「未支持」 |

对应 Xray 源码：入站/出站的 `settings` 在 Xray 中本身就是 `json.RawMessage` **[已核实 `infra/conf/xray.go`]**，由协议名决定内部结构。模型采用同样的结构：`settings` 的具体类型由 `protocol` 决定；协议名不在已支持清单中时，`settings` 落入透传结构。

## 4. 通用值类型（`domain/types.py`）

| 类型 | JSON 形态 | 说明 |
|---|---|---|
| `PortRange` | 整数、`"a-b"` 字符串，或两者的数组 | Xray `PortList`，接受多种形态 **[已核实字段存在，形态待核实]** |
| `Address` | 字符串 | 可为 IP、域名、`localhost` 等 **[待核实]** |
| `StringList` | 字符串或字符串数组 | Xray 多个字段接受两种形态 **[待核实]** |
| `Duration` | 整数或带单位字符串 | 用于 policy 等 **[待核实]** |

原则：解析时**保留原始形态**。`"port": "1080"` 不会在导出时变成 `1080`。为此，通用值类型在内存中同时保存「原始 JSON 值」和「解析后的视图」：校验和表单用视图，导出用原始值。

## 5. 模型清单

### 5.1 顶层 `Config`

| 字段 | 模型种类 | 出处 |
|---|---|---|
| `log` | 已知结构 | [已核实] |
| `api` | 透传 → M1 后转已知 | [已核实存在] |
| `inbounds` | `list[Inbound]` | [已核实] |
| `outbounds` | `list[Outbound]` | [已核实] |
| `routing` | 已知结构 | [已核实] |
| `dns` | 已知结构 | [已核实] |
| `policy` | 已知结构 | [已核实] |
| `stats` | 透传 → M1 后转已知 | [已核实存在] |
| `reverse` | 透传，首版不转已知 | [已核实存在] |
| `transport` | 进 `extra`，并触发错误级提示 | [已核实：已移除] |
| `env`、`metrics`、`fakeDns`、`observatory`、`burstObservatory`、`version`、`geodata` | 进 `extra` | [已核实存在] |

`extra` 中的已知顶层段在 TUI 总览里单独列出名称并标「未支持（原样保留）」，不与真正未知的键混在一起。

### 5.2 入站 / 出站条目

入站：`listen`、`port`、`protocol`、`settings`、`streamSettings`、`tag`、`sniffing` **[已核实]**。
出站：`protocol`、`settings`、`sendThrough`、`tag`、`streamSettings`、`proxySettings`、`mux`、`targetStrategy` **[已核实]**。

协议清单见 [config-spec.md](./config-spec.md) §2。

### 5.3 引用索引（`domain/refs.py`）

提供只读查询，供 `validation.reference` 和 TUI 的标签选择器共用：

- `inbound_tags()`、`outbound_tags()`：按出现顺序列出所有标签。
- `find_duplicates()`：重复的标签及其位置。
- `references_to(tag)`：反向查找哪些规则引用了某标签（删除出站前提示影响范围）。

是否允许无标签入站/出站、重复标签是否报错 **[待核实]**，以 Xray 的 `Config.Build` 逻辑为准。

## 6. 序列化

### 6.1 解析

```
JSON 文本
 → json.loads（严格模式；是否接受注释见 §6.4）
 → codec.decode：按键名匹配字段声明；未匹配进 extra
 → 校验基本类型（如 inbounds 不是数组 → 记录结构问题，保留原值）
```

结构不符时（例如 `inbounds` 写成了对象），模型把原值挂到该字段的 `invalid_raw` 槽位，保证不丢，并由结构校验报错。

### 6.2 写出

- `json.dumps(ensure_ascii=False, indent=2)` + 末尾换行。
- 不排序键。
- 不输出 `UNSET` 字段。
- 通用值类型输出原始形态。

### 6.3 等价性定义

「无损」指 **解析后深度相等**，不保证字节级一致：缩进、空白、键的相对顺序可能变化。数字的文本形态（如 `1e2` 与 `100.0`）不保证一致。

### 6.4 待核实项

| 编号 | 问题 | 影响 |
|---|---|---|
| D-1 | Xray 的 JSON 读取器是否接受 `//` 注释与尾逗号 | 若接受，导入时需同样宽松，否则用户的可用配置会被拒 |
| D-2 | 数字形态往返：Xray 对整数与浮点是否有区分要求 | 决定是否需要保留数字原文 |

> 本轮撰写时终端与 `Xray-core/` 源码不可访问，D-1、D-2 未能现场核实，列入 M1 首批。

## 7. 不变式

以下不变式由测试守护：

1. 对任意可导入配置：`decode(encode(decode(text)))` 与 `decode(text)` 深度相等。
2. `encode` 输出中不存在值为 `UNSET` 的键。
3. 任意数组在往返后元素顺序与内容一致。
4. `extra` 中的内容往返后深度相等。
5. 模型模块不 import `serialization`、`json` 及任何上层模块。
