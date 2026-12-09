# 详细设计：序列化与值树

> 上位文档：[architecture.md](../architecture.md)。
> 决策依据：[ADR-0005](../adr/0005-jsonc-ordered-value-tree.md)（JSONC + 有序值树）、[ADR-0006](../adr/0006-field-spec-single-source.md)（声明表）。
> 模型见 [domain-model.md](./domain-model.md)；事实出处见 [reference.md](../reference.md)。

## 1. 目标

1. 读入 Xray 实际接受的 JSON（含注释），语法错误给出精确行列。
2. 值树保留：键顺序、键的原始拼写、注释、数字与字符串的原始字面量。
3. 值树 ↔ 领域对象互转，未知键与结构不符的值不丢。
4. 写出可预测：复用源文件缩进宽度（无源文件时默认 2 空格）、保留空白行、末尾换行、不排序键（[ADR-0009](../adr/0009-lossless-blank-lines-and-indent.md)）。

## 2. scanner

### 2.1 语法范围

- RFC 8259 JSON + 注释：`//` 行注释、`/* */` 块注释、`#` 行注释——与 Xray 的宽松读取器一致 **[已核实 `infra/conf/serial/loader.go:46`]**。
- 字符串内出现的 `//`、`#` 不算注释。
- 单引号字符串**不支持**，尾逗号**不支持**（Xray 同样不支持）。
- 数字与字符串保留原始字面量。

### 2.2 位置与错误

```go
type SyntaxError struct {
    Line, Col, Offset int
    Msg               string
}
```

行列口径与 Xray 的报错（「failed to read config file at line X char Y」）保持一致，便于用户对照。

### 2.3 注释挂载规则

| 位置 | 挂载 |
|---|---|
| 键之前、独占一行的注释 | 该键的 `Before` |
| 键值之后、同一行的注释 | 该键的 `After` |
| 对象 / 数组结束后的注释 | 容器的 `Trailing` |
| 文件末尾的注释 | 根节点的 `Trailing` |

块注释按原文本保留（含换行）。写回时按原位输出。

## 3. 值树

```go
type Value interface{ isValue() }

type Object struct {
    Keys     []Key     // 有序
    Trailing Comments
}

type Key struct {
    Name   string      // 原始拼写
    Value  Value
    Before Comments
    After  Comments
}

type Array  struct{ Items []Value; Trailing Comments }
type String struct{ Raw, Decoded string }
type Number struct{ Raw string }   // 不做 float/int 归一
type Bool   struct{ V bool }
type Null   struct{}
```

两个关键点：

- `Number` 只存原始字面量，不转 `float64`——否则 `1e2` 会变成 `100.0`，Xray 解到整型字段会直接报类型错误。
- `String` 同时存原文与解码值；未被编辑时导出用原文，被编辑后用标准转义。

## 4. decode：值树 → 领域对象

```
值树 → 按声明表匹配键 → 反射写入字段
     → 未知键 / 结构不符 → extra（RawField）
     → protocol 决定 settings 的具体类型
```

### 4.1 键匹配策略

1. 精确匹配 `FieldSpec.Name`；
2. 未命中则做**大小写不敏感**匹配（与 Go `encoding/json` 语义一致 **[已核实：官方示例 `"loglevel"` 匹配 `json:"logLevel"`]**）；
3. 仍未命中 → 未知键，进 `extra`。

无论命中哪一级，都记录该键的**原始拼写**，导出时按原拼写写回。规范拼写只在「用户新增该字段」时使用。

### 4.2 重复键

- 完全相同的键出现两次：全部保留（不丢数据），绑定值取后出现者，并产生 `structure.duplicate_key` 警告。
- 仅大小写不同的键：全部保留，产生 `structure.duplicate_key_ci` 警告。

Xray 自身会取其中一个（后出现者），工具不替用户决定，但必须提示。

### 4.3 结构不符

值与声明的形状不符时（期望数组实际是对象等）：**不返回 error**，把该键以 `RawField{Invalid: true}` 存入 `extra`，由结构校验报 `structure.type_mismatch`。这样既不丢数据，也不会让编解码层抛异常打断导入。

### 4.4 不做的事

不做归一化、不补默认值、不合并同义键、不重排数组。

## 5. encode：领域对象 → 值树 → 文本

1. 按 `base.order`（导入时的键顺序）写出仍然存在的键；
2. 追加新增的已知字段（声明表顺序）；
3. 追加新增的未知键；
4. `unset` 的键不写出；`null` 写出为 `null`；
5. 未被编辑的字符串与数字用原始字面量；
6. 注释按挂载位置写回。

文本输出：2 空格缩进、UTF-8 原样输出（不转义非 ASCII）、末尾换行、**不排序键**。

## 6. 等价性定义

「无损」指**值树深度相等**，包含：键集合与键顺序、键的原始拼写、值的类型与内容、数字与字符串的原始字面量、注释、空白行（键前注释之前/之后、数组元素前）。

缩进宽度作为输出格式属性由根对象的 `IndentWidth` 承载，随写回复用，但不参与值树相等判定。

不保证字节级一致：

- 字符串的转义形式可能变化（例如 `\/` 写成 `/`）——仅当该字符串被编辑过；
- 新增条目按当前缩进宽度写出，源文件若混用多种宽度则统一为根对象检测到的宽度。

## 7. 错误位置

- 语法错误：`jsonx.SyntaxError{Line, Col, Offset}`，导入对话框直接显示。
- 结构问题：不带位置，由 `validation` 的 `Issue.Path` 定位（见 [domain-model.md](./domain-model.md) §7）。

## 8. 测试与 spike

本文件是 M2 的主要风险点，spike 清单：

| 项 | 内容 |
|---|---|
| scanner 边界 | 转义与代理对、字符串内的 `//` 与 `#`、嵌套容器内的注释、容器末尾注释、跨行块注释、非法输入的行列准确性 |
| 字面量保真 | `1e2`、`1.0`、`-0`、`1E+2`、超大整数、`\u4e2d` 与 `中` |
| 键匹配 | 精确、大小写不敏感、重复键、仅大小写不同的键 |
| 往返 | `Xray-examples` 的 96 个可解析 `.jsonc` 样本 + 手工构造样本（三态、未知键、未支持协议、已移除段、深层嵌套、空数组）；另 2 个上游无效语法样本用于错误测试 |
| 注释 | 挂载与写回；仅注释不同的两个文件往返后仍等价 |
| 性能 | 200 条规则规模的配置解析 + 编码在 50 ms 内，避免表单实时校验卡顿 |

## 9. 待核实

| 编号 | 问题 | 影响 |
|---|---|---|
| D-1 | **已核实（2026-12-07）**：整型字段使用 `uint16` / `uint32` / `int16` 等反序列化，浮点或 `1e2` 不能绑定到这些字段（M1-12） | `jsonx` 保留原始字面量；校验按 FieldSpec 的目标整数类型报错，不做数值归一 |
| D-2 | 是否存在「必须显式写 `null`」才有意义的字段 | 决定表单是否需要「显式写 null」的入口。**已决定不提供**（OQ-11 已关闭），见 [tui.md](./tui.md) §4.4 |

> 原 D-1「Xray 是否接受注释与尾逗号」已核实：接受 `//`、`/* */`、`#` 注释，**不接受**尾逗号（见 [reference.md](../reference.md) §3.2）。
