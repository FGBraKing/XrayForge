# ADR-0005：自写 JSONC scanner 与有序值树

- 状态：已接受
- 日期：2026-12-07

## 背景

三条已核实的事实同时落在编解码上，而 `encoding/json` 一条也满足不了：

1. **Xray 接受带注释的 JSON**：`//`、`/* */`、`#` 都会被剥离（`reference/Xray-core/infra/conf/serial/loader.go:46` 的宽松读取器），扩展名 `.jsonc` 同样被识别为 JSON（`core/config.go:82`）。**官方示例库 98 个配置文件全部是 `.jsonc`，没有一个 `.json`**（见 [reference.md](../reference.md) §2）。
2. **键匹配不区分大小写**：Go 的 `encoding/json` 对字段名做大小写不敏感匹配，所以官方示例里的 `"loglevel"` 能匹配源码的 `json:"logLevel"`（`infra/conf/log.go:21`）。
3. **数字字面量必须原样保留**：`1e2` 若被改写成 `100.0`，Xray 解到整型字段会直接报类型错误。

`encoding/json` 的问题：不解码注释；解到 `map` 丢键顺序；解到结构体丢未知字段；大小写不敏感是隐式行为，无法记录原始拼写。

## 决策

自写一个 JSONC scanner，产出 `jsonx.Value` 有序值树（叶子包 `internal/jsonx`，不依赖任何其他内部包）：

- 节点种类：Object（**有序**键列表）、Array、String、Number（**保留原始字面量**）、Bool、Null。
- **注释作为节点元数据保留**（键前注释、行尾注释），写回时按原位输出。默认保留，不丢弃。
- 每个键记录**原始拼写**。已知字段按「精确匹配优先、大小写不敏感兜底」绑定到声明表，导出时用原始拼写写回。
- 同一对象内出现多个仅大小写不同的键：**全部保留**（不丢数据），并产生 `structure.duplicate_key_ci` 警告。
- scanner 记录行列，语法错误给出精确位置；值树节点本身**不存位置**（校验路径由遍历计算，见 [domain-model.md](../design/domain-model.md) §7）。
- 解析不做任何归一化。

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| 预剥离注释（空格填充）+ `encoding/json` Token() | 注释必然丢失。官方示例全带注释，往返后文件明显变差，且用户会认为工具在破坏配置 |
| `tailscale/hujson` | 标准化后同样丢注释；引入第三方依赖，许可需核对 |
| 复制上游 `infra/conf/json` 的剥离器 | MPL-2.0，带来许可义务 |
| 解到 `map[string]json.RawMessage` | 丢键顺序，无法在不改写顺序的前提下保序写回 |

## 后果

- 正面：注释、数字字面量、键顺序、键拼写、未知字段一次性全部保住；`Xray-examples` 全样本可导入，M2 的往返退出条件才成立。
- 负面：约 400 行 scanner 加大量边界测试（转义、Unicode 代理对、嵌套对象内的注释、数组与对象末尾的注释、注释在字符串内不应被识别等）。这是 M2 的主要风险点，必须先做 spike。
- 注释保留的边界：注释挂在节点上按原位写回；空白行与缩进原本列为「不保证保留」。**2026-12-09 修订**：该条款已由 [ADR-0009](./0009-lossless-blank-lines-and-indent.md) 推翻，空白行与源文件缩进宽度现纳入无损范围（等价性定义见 [serialization.md](../design/serialization.md) §6）。
- 降级路径：若 M2 评估认为注释保留成本过高，可退为「导入时统计注释数量并提示、导出丢弃」，但必须先提 ADR 修订本条（OQ-8），不得在实现中静默降级。
