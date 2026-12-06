# 详细设计：Xray-core 集成

> 上位文档：[architecture.md](../architecture.md)。决策依据：[ADR-0004](../adr/0004-native-validation-via-subprocess.md)。
> 需求：spec.md §4.4。

## 1. 边界

`xray/` 模块只做三件事：

1. 判断二进制是否可用。
2. 探测版本。
3. 调用 `run -test` 校验一份配置。

**绝不**调用 `xray run`（不带 `-test`）、不启动服务、不下载或更新 Xray、不管理进程。

## 2. 状态模型

```python
class BinaryState(Enum):
    UNSET        # 未配置路径
    NOT_FOUND    # 路径不存在或是目录
    NOT_EXECUTABLE
    NOT_XRAY    # 可执行但 version 输出无法识别
    READY       # 可用，version 可解析
```

| 状态 | 界面显示 | 原生校验 |
|---|---|---|
| `UNSET` | 未配置 | 不可用 |
| `NOT_FOUND` | 路径不存在：<路径> | 不可用 |
| `NOT_EXECUTABLE` | 不可执行：<路径> | 不可用 |
| `NOT_XRAY` | 不是有效的 Xray：<路径> | 不可用 |
| `READY` | 可用（26.11.9） | 可用 |

任何非 `READY` 状态下调用原生校验，都返回 `xray.unavailable`，原因取自状态。

## 3. 探测

### 3.1 可用性

```
binary.probe(path) → BinaryState
```

1. `path` 为空 → `UNSET`。
2. `os.stat`：不存在或是目录 → `NOT_FOUND`；无执行位 → `NOT_EXECUTABLE`。
3. 调用 `version`（超时 5 秒），按 §3.2 解析；失败 → `NOT_XRAY`。

探测在每次进入配置列表页时执行一次并缓存，用户在设置页修改路径后重新探测。

### 3.2 版本

```
version.parse("Xray 26.11.9 (…) …") → (26, 11, 9)
```

**[已核实]** 版本号由 `Version_x`、`Version_y`、`Version_z` 三个字节拼成 `x.y.z`，输出前缀为 `Xray `（`core/core.go`）。

正则：`^Xray (\d+)\.(\d+)\.(\d+)`，取 stdout 首行。

## 4. 原生校验

```
runner.test_config(binary, json_text, asset_dir=None, timeout=30.0) → NativeResult
```

### 4.1 命令

```
<binary> run -test -c <tmpdir>/config.json
```

**[已核实]** `run` 子命令有 `-test`、`-config` / `-c`、`-format`、`-confdir`、`-dump` 参数；`-test` 成功打印 `Configuration OK.` 并以 0 退出，失败打印 `Failed to start: …` 并以 23 退出（`main/run.go`）。

### 4.2 执行

| 项 | 做法 |
|---|---|
| 临时目录 | 系统临时目录下新建，权限 0700；配置文件权限 0600 |
| 环境变量 | 只继承 `PATH`、`HOME`、`LANG`/`LC_*`、`TERM`；设置资产目录时加入 `XRAY_LOCATION_ASSET` **[待核实]** |
| 工作目录 | 临时目录 |
| 超时 | 默认 30 秒；超时后终止子进程并返回 `xray.timeout` |
| 清理 | `finally` 中删除整个临时目录；删除失败只记日志，不再抛出 |
| 并发 | 同一会话同时只跑一个原生校验 |

### 4.3 结果映射

见 [validation.md §5](./validation.md)。

### 4.4 待核实

| 编号 | 问题 | 如果答案是「会」 |
|---|---|---|
| X-1 | `-test` 是否会读取 geoip.dat / geosite.dat | 配置含 `geoip:` / `geosite:` 规则时，缺资产会校验失败；需要资产目录设置，并给用户明确提示 |
| X-2 | `-test` 是否会实际监听端口 | 若会，端口被占用会导致校验失败，需在提示中说明 |
| X-3 | 资产目录环境变量的准确名称 | 决定设置项如何传递 |
| X-4 | 是否存在 0 / 23 之外的退出码 | 决定 `xray.unknown_result` 的触发条件 |

这四项在 M4 开始前于隔离环境实测。

## 5. 与校验层的接口

```
xray.runner.test_config(...)        # 只返回 NativeResult，不了解 Issue
        ↓
validation.engine                   # 把 NativeResult 转为 Issue
```

`xray` 不依赖 `validation`，转换在 `validation` 一侧完成。

## 6. 测试

| 测试 | 方式 |
|---|---|
| 版本解析 | 多种 `version` 输出的固定样本 |
| 状态判定 | 不存在的路径、目录、无执行位的文件、非 Xray 的可执行脚本 |
| 成功 / 失败 / 超时 | 用一个假的 `xray` 脚本模拟三种输出与退出码 |
| 清理 | 调用后临时目录不存在，包括超时路径 |
| 真实二进制 | 集成测试，二进制不可用时 `pytest.skip` |

假 `xray` 脚本放在 `tests/fixtures/fakebin/`，内容只做 `echo` + `exit`，不依赖真实 Xray，保证单元测试可在任何机器上跑。
