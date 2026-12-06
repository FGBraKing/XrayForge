# 详细设计：校验

> 上位文档：[architecture.md](../architecture.md)。需求：spec.md §4.3。

## 1. 结果模型

```python
class Severity(Enum): ERROR = "error"; WARNING = "warning"; INFO = "info"

class Source(Enum): STRUCTURAL; FIELD; SEMANTIC; REFERENCE; VERSION; XRAY

@dataclass
class Issue:
    severity: Severity
    code: str          # 见 §3
    path: str          # 配置路径，如 "outbounds[2].settings.vnext[0].address"；无法定位时为 "$"
    message: str       # 哪里错、为什么错
    suggestion: str    # 下一步怎么改；可为空串
    source: Source
```

## 2. 管线

```
validate(config, native: bool, settings) → list[Issue]

 ① structural   输入：Config          输出：结构问题
 ② field        输入：Config          读取字段元数据中 verified 的约束
 ③ semantic     输入：Config          单对象内的逻辑一致性
 ④ reference    输入：Config + refs    标签引用
 ⑤ version      输入：Config + 已探测的 Xray 版本
 ⑥ xray（可选） 输入：JSON 文本        调用 run -test
```

规则：

- ① 发现 error 时，②~④ 仍然执行，但跳过结构损坏的子树；⑥ 不执行（原生校验必然失败，没有信息量）。
- ②~⑤ 只使用 `verified=True` 的元数据。
- 各级相互独立，可单独调用；TUI 在表单编辑时只跑 ①~④（快），`Ctrl+V` 或保存/导出时跑全量。
- 校验是纯函数：不修改配置，不产生副作用（⑥ 会产生临时文件，由 runner 负责清理）。

## 3. 错误码

| 级别 | 错误码 | 含义 | 严重级别 |
|---|---|---|---|
| structural | `structure.type_mismatch` | 字段类型不符（如 `inbounds` 不是数组） | error |
| structural | `structure.not_object` | 期望对象，实际是标量或数组 | error |
| structural | `structure.unknown_protocol` | `protocol` 不在 26.11.9 的 loader 清单中 | error |
| structural | `structure.removed_section` | 顶层 `transport` 存在 | error |
| field | `field.required` | 必填字段缺失 | error |
| field | `field.enum` | 取值不在允许集合内 | error |
| field | `field.range` | 数值越界 | error |
| field | `field.pattern` | 字符串格式不符（如 UUID、端口范围） | error |
| field | `field.condition` | 条件依赖不满足（如启用某选项时另一字段必填） | error |
| semantic | `semantic.duplicate_tag` | 入站或出站 `tag` 重复 | **[待核实]** |
| semantic | `semantic.port_conflict` | 同一监听地址上的端口区间重叠 | warning |
| semantic | `semantic.target_conflict` | 路由规则同时写了 `outboundTag` 和 `balancerTag` | **[待核实]** |
| reference | `reference.unknown_inbound_tag` | `inboundTag` 引用不存在的入站 | error |
| reference | `reference.unknown_outbound_tag` | `outboundTag` 引用不存在的出站 | error |
| reference | `reference.unknown_balancer_tag` | `balancerTag` 引用不存在的负载均衡器 | error |
| reference | `reference.empty_selector` | 负载均衡器的 `selector` 为空或全部指向不存在的出站 | error |
| reference | `reference.dangling_dns_tag` | `dns.servers[].tag` 无引用方 | info |
| version | `version.binary_mismatch` | 二进制版本与 26.11.9 不一致 | info |
| version | `version.unsupported_field` | 字段超出 `since`/`until`（首版不会触发） | warning |
| xray | `xray.config_rejected` | `run -test` 返回配置错误 | error |
| xray | `xray.unavailable` | 二进制未配置 / 路径无效 / 无法执行 | error |
| xray | `xray.timeout` | 超过超时时间 | error |
| xray | `xray.unknown_result` | 退出码不在已知集合内 | warning |

**[待核实]** 的条目取决于 Xray 自身的处理方式：如果 Xray 对该情况有自己的报错，本工具给出同级别的提示即可；如果 Xray 允许，则降为 warning 或删除该规则。M1-9 核实。

`xray.unavailable` 与 `xray.timeout` 是 error 而不是 info：原生校验没有完成，就不能把配置标为「校验通过」。

## 4. 各级细则

### 4.1 结构校验

遍历 `Config` 树，对照字段声明的类型：

- 期望数组、实际不是 → `structure.type_mismatch`，该子树不再深入。
- 入站/出站的 `protocol` 不在清单中 → `structure.unknown_protocol`，建议「改为受支持的协议名，或删除该条目」。
- 顶层 `transport` 存在 → `structure.removed_section`，建议「Xray 已移除全局 transport，请改用入站/出站的 streamSettings」。

### 4.2 字段校验

读取字段元数据，逐字段执行。对通用值类型（`PortRange` 等）校验其解析视图；解析失败即报错，原始值保留不动。

`field.condition` 的依赖关系以表格形式写在 `validation/field.py` 中，每条依赖注明源码出处。

### 4.3 语义校验

`semantic.port_conflict` 是 warning 而不是 error：端口重叠是否真的冲突取决于监听地址（`127.0.0.1` 与 `0.0.0.0` 同端口在多数系统上可以并存），本工具不做完整判断。

### 4.4 引用校验

使用 `domain/refs.py` 的索引。已知引用关系：

| 来源字段 | 指向 |
|---|---|
| `routing.rules[].inboundTag` | `inbounds[].tag` |
| `routing.rules[].outboundTag` | `outbounds[].tag` |
| `routing.rules[].balancerTag` | `routing.balancers[].tag` |
| `routing.balancers[].selector` | `outbounds[].tag` |
| `routing.balancers[].fallbackTag` | `outbounds[].tag` **[待核实]** |
| `api.tag`、`dns.tag` 等带 `tag` 的段的被引用关系 | **[待核实]** |

规则不匹配任何目标时走哪个出站、是否要求存在 `direct` 之类的默认出站 **[待核实]**（M1-8）。

### 4.5 版本校验

比较 `xray.version` 探测到的版本与常量 `ALIGNED_VERSION = (26, 11, 9)`：

- 相等：不产生 Issue。
- 不等：`version.binary_mismatch`，info，说明「本工具的字段规则按 26.11.9 整理，当前二进制为 x.y.z」。
- 未能探测：不产生 Issue（可用性问题已由 `xray.unavailable` 报告）。

## 5. 原生校验

```
runner.test_config(binary, json_text, asset_dir, timeout=30s) → NativeResult
```

| 情况 | 退出码 | 结果 |
|---|---|---|
| 配置有效 | 0，输出含 `Configuration OK.` | `NativeResult(ok=True)` |
| 配置无效 | 23，输出 `Failed to start: <原因>` | `NativeResult(ok=False, message=<原因>)` |
| 超时 | — | code=`xray.timeout` |
| 无法启动 / 路径无效 | — | code=`xray.unavailable` |
| 其他退出码 | 其他 | code=`xray.unknown_result`，保留原始输出 |

**[已核实]** 退出码 0 / 23 与两种输出（`main/run.go`）。

处理流程：

1. 把 JSON 写入私有临时目录下的 `config.json`（目录 0700，文件 0600）。
2. 以最小环境变量启动子进程；若设置了资产目录，则传入 `XRAY_LOCATION_ASSET` **[待核实 变量名]**。
3. 捕获 stdout + stderr，超时后终止进程。
4. 在 `finally` 中删除临时目录。
5. 原始输出先经 `redact`，再生成 Issue。

错误定位：Xray 的报错文本多数包含字段路径或标签名。runner 尝试用正则从中提取路径片段，成功则填入 `Issue.path`，否则填 `"$"`。不追求精确定位，原始输出完整保留在 `message` 中。

## 6. 凭据脱敏（`validation/redact.py`）

- 输入：任意文本（原生校验输出、日志行）。
- 步骤：
  1. 从配置中收集所有 `secret=True` 字段的**值**，建立敏感值集合。
  2. 对文本中出现的每个敏感值做替换，替换为 `<redacted>`。
  3. 额外按键名做一次正则兜底（`"password"\s*:\s*"[^"]*"` 等）。
- 步骤 2 很关键：原生校验的报错可能直接回显字段值而不带键名，按键名匹配挡不住。
- 敏感值为空串或长度小于 4 时不做替换，避免把 `1` 之类的值全替换掉导致信息不可读。

## 7. 测试

| 测试 | 内容 |
|---|---|
| 每个错误码一个正例一个反例 | 确认规则在应报时报、不应报时不报 |
| 未核实字段 | 构造一个 `verified=False` 的字段，确认不产生 `field.*` |
| 路径准确性 | 嵌套结构的 Issue.path 与节点位置一致 |
| 脱敏 | 值回显、键名回显两种报错文本都被脱敏 |
| 原生校验 | 有二进制时跑真实 `run -test`；无二进制时 `pytest.skip` 并在报告中注明 |
| 原生校验清理 | 调用后临时目录不存在 |
