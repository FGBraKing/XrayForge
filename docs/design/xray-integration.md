# 详细设计：Xray-core 集成

> 上位文档：[architecture.md](../architecture.md)。决策依据：[ADR-0004](../adr/0004-native-validation-via-subprocess.md)。
> 需求：spec.md §4.4。事实出处见 [reference.md](../reference.md)。
> 约束：`xray` 不 import 任何内部包。

## 1. 边界

`xray/` 模块只做三件事：

1. 判断二进制是否可用。
2. 探测版本。
3. 调用 `run -test` 校验一份配置。

**绝不**调用不带 `-test` 的 `xray run`、不启动服务、不下载或更新 Xray、不管理进程生命周期。

## 2. 状态模型

```go
type BinaryState int

const (
    StateUnset BinaryState = iota // 未配置路径
    StateNotFound                 // 路径不存在或是目录
    StateNotExecutable            // 无执行位
    StateNotXray                  // 可执行但 version 输出无法识别
    StateReady                    // 可用，version 可解析
)
```

| 状态 | 界面显示 | 原生校验 |
|---|---|---|
| `Unset` | 未配置 | 不可用 |
| `NotFound` | 路径不存在：<路径> | 不可用 |
| `NotExecutable` | 不可执行：<路径> | 不可用 |
| `NotXray` | 不是有效的 Xray：<路径> | 不可用 |
| `Ready` | 可用（26.12.22） | 可用 |

任何非 `Ready` 状态下调用原生校验，都返回 `xray.unavailable`，原因取自状态。

## 3. 探测

### 3.1 可用性

```go
func Probe(ctx context.Context, path string) (BinaryState, Version, error)
```

1. `path` 为空 → `Unset`。
2. `os.Stat`：不存在或是目录 → `NotFound`；无执行位 → `NotExecutable`。
3. 调用 `version`（`context` 超时 5 秒），按 §3.2 解析；失败 → `NotXray`。

探测在每次进入配置列表页时执行一次并缓存，用户在设置页修改路径后重新探测。

### 3.2 版本

```go
func ParseVersion(stdout string) (Version, bool)
```

**[已核实]** `xray version` 输出**两行**，首行形如 `Xray 26.12.22 (Xray, Penetrates Everything.) Custom (go1.x darwin/arm64)`（`core/core.go:67` 的 `VersionStatement`，版本值由 `common/version/version.go:6-8` 提供）。

正则：`^Xray (\d+)\.(\d+)\.(\d+)`，取 stdout 首行。注意 `run -test` 的输出里**同样以版本行开头**（`main/run.go:82`），解析校验结果时必须跳过。

## 4. 原生校验

```go
func (r *Runner) Check(ctx context.Context, text []byte) NativeResult
```

### 4.1 命令

```
<binary> run -test -c <tmpdir>/config.json -format json
```

**[已核实]** `run` 子命令有 `-test`、`-config` / `-c`、`-format`、`-confdir`、`-dump` 参数；`-test` 成功打印 `Configuration OK.` 并以 0 退出，失败打印 `Failed to start: …` 并以 23 退出（`main/run.go:85`、`:87`、`:91`）。

显式传 `-format json`，不依赖临时文件的扩展名与 auto 探测（`core/config.go:82`）。

### 4.2 执行

| 项 | 做法 |
|---|---|
| 临时目录 | `os.MkdirTemp` 新建，权限 0700；配置文件权限 0600 |
| 环境变量 | **白名单**：只传 `PATH`、`HOME`、`LANG`、`LC_*`、`TERM`；设置资产目录时加 `XRAY_LOCATION_ASSET`，证书目录时加 `XRAY_LOCATION_CERT` |
| 禁止传入 | `xray.location.config` / `XRAY_LOCATION_CONF`——该变量指向的目录会被一并读入并与临时配置**合并**（`main/run.go:172`），会导致与当前配置无关的报错或虚假通过 |
| 工作目录 | 临时目录 |
| 超时 | `context.WithTimeout` 默认 30 秒；超时后终止**进程组**（`Setpgid` + `kill(-pgid)`），避免子进程残留 |
| 清理 | `defer os.RemoveAll(tmpdir)`；删除失败只记日志，不再抛出 |
| 并发 | 同一会话同时只跑一个原生校验 |

### 4.3 结果映射

| 情况 | 判定 | 结果 |
|---|---|---|
| 退出码 0 且输出含 `Configuration OK.` | 成功 | `NativeResult{OK: true}` |
| 退出码 23 且输出含 `Failed to start:` | 配置被拒 | `xray.config_rejected`，`Message` 取 `Failed to start:` 之后的文本 |
| 退出码 23 且输出命中环境缺失关键词 | 环境缺失 | Runner 先返回 `xray.config_rejected`；`validation` 根据文本改判 `xray.env_missing`（见 [validation.md](./validation.md) §5） |
| 超时 | — | `xray.timeout` |
| 无法启动 / 路径无效 | — | `xray.unavailable` |
| 其他退出码 | — | `xray.unknown_result`，保留原始输出 |

已知退出码 **[已核实]**：0（成功）、23（配置错误）、255（`server.Start()` 失败，`-test` 路径不会到达）、1（`log.Fatalln` 等）。

## 5. 已核实的运行时依赖

原 X-1 ~ X-4 四项待核实已全部闭环：

| 编号 | 问题 | 结论 |
|---|---|---|
| X-1 | `-test` 是否读取 geoip.dat / geosite.dat | **会**。路由/DNS 规则中的 `geoip:` / `geosite:` 在 Build 阶段解析并校验文件（`infra/conf/router.go:183` 起），而 `startXray()` 在 `-test` 判断之前执行（`main/run.go:83`）。缺资产时校验失败，需提示用户配置资产目录 |
| X-2 | `-test` 是否实际监听端口 | **不会**。`-test` 分支在 `server.Start()` 之前退出（`main/run.go:91`、`:95`） |
| X-3 | 资产/证书目录环境变量名 | `xray.location.asset` / `XRAY_LOCATION_ASSET`、`xray.location.cert` / `XRAY_LOCATION_CERT`（`common/platform/platform.go:13`、`:14`）；路径基准是这些目录或可执行文件所在目录，**不是配置文件所在目录** |
| X-4 | 是否存在 0 / 23 之外的退出码 | 存在：255、1（见 §4.3） |

**证书文件已实测并自动化（2026-12-07，OQ-9 已关闭）**：`certificateFile` 会在 Build 阶段读取。真实 26.11.9 二进制对含不存在证书路径的配置输出 `failed to parse certificate … no such file or directory`，由 validation 归类为 `xray.env_missing` warning。`TestRealBinaryIntegration` 在设置 `XRAYFORGE_TEST_XRAY` 时覆盖成功、routing 拒绝与证书缺失三条真实路径。

## 6. 与校验层的接口

```
xray.Runner.Check(ctx, text) → NativeResult      # 只返回结果，不了解 Issue
        ↓（app 注入为 validation.NativeChecker）
validation.engine                                # 脱敏、分类、生成 Issue
```

`xray` 不依赖 `validation`，转换在 `validation` 一侧完成。

## 7. 测试

| 测试 | 方式 |
|---|---|
| 版本解析 | 多种 `version` 输出的固定样本（含两行输出、构建信息带 `-dirty`、非 Xray 输出） |
| 状态判定 | 不存在的路径、目录、无执行位的文件、非 Xray 的可执行脚本 |
| 成功 / 失败 / 超时 | 用假 `xray` 脚本模拟三种输出与退出码 |
| 环境变量白名单 | 假脚本回显环境变量，断言不含 `XRAY_LOCATION_CONF` |
| 进程清理 | 超时后进程组内无残留进程 |
| 临时文件清理 | 调用后临时目录不存在，包括超时路径 |
| 真实二进制 | 集成测试，用 `XRAYFORGE_TEST_XRAY` 指定；未设置则 `t.Skip` 并在报告中注明 |

假 `xray` 脚本放在 `internal/xray/testdata/fakebin/`，内容只做 `echo` + `exit`，不依赖真实 Xray。仅支持 macOS / Linux（脚本为 shell），Windows 不在首版目标平台内。
