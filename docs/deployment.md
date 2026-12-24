# 部署与运行

> 面向部署者与使用者：如何构建、安装、配置、升级和卸载 XrayForge。
> 日常操作见 [usage.md](./usage.md)；数据目录与文件布局的设计见 [design/storage.md](./design/storage.md) §1；Xray 调用规则见 [design/xray-integration.md](./design/xray-integration.md)。
> 产品边界见 [intent.md](./intent.md) §5：本工具只读写配置文件并调用 Xray 做校验，**不启动、不守护、不部署** Xray 进程。

## 1. 部署形态

XrayForge 是一个本地终端应用，单进程运行，没有后台服务、网络监听或数据库。

| 项 | 要求 |
|---|---|
| 操作系统 | macOS / Linux（Windows 不在首版目标平台内） |
| 终端 | UTF-8；最小可用尺寸 **80×24**，更小会显示「终端过小」 |
| 构建工具 | Go **1.27.4**（见 `go.mod`）；不启用 CGO |
| Xray-core | **可选**。只有原生校验需要；本工具不下载、不安装、不更新 Xray |
| 网络 | 运行期不需要网络访问 |

仓库当前不提供预编译安装包或系统服务单元（见 [architecture.md](./architecture.md) §1.1「分发」）；从源码构建后在本地运行。

## 2. 构建

在仓库根目录执行：

```bash
go build -trimpath -o xrayforge ./cmd/xrayforge
./xrayforge --version
```

需要产出可分发到同架构机器的静态二进制时：

```bash
CGO_ENABLED=0 go build -trimpath -o xrayforge ./cmd/xrayforge
```

交叉编译到 Linux：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o xrayforge-linux-amd64 ./cmd/xrayforge
```

构建产物只有一个可执行文件；运行时不依赖仓库内的其他文件。Xray-core 源码与官方示例目录 `reference/` 仅用于开发期核对，不参与运行。

## 3. 安装

把二进制放到 `PATH` 中的目录即可。单用户安装示例：

```bash
mkdir -p ~/.local/bin
install -m 0755 xrayforge ~/.local/bin/xrayforge
xrayforge --version
```

系统级安装（需要管理员权限）：

```bash
sudo install -m 0755 xrayforge /usr/local/bin/xrayforge
```

确认安装：

```bash
command -v xrayforge
xrayforge --version
```

没有 `install` 命令时，用 `cp` 后 `chmod 0755` 等价完成。项目不提供 `systemd` / `launchd` 服务单元，也不需要在后台常驻。

## 4. 首次运行

```bash
xrayforge
```

启动后进入「配置库」。没有配置时可按 `n` 新建，或按 `i` 导入 JSON / JSONC 文件。

也可以把配置文件路径作为启动参数，解析后直接打开：

```bash
xrayforge ./config.jsonc
```

该动作先建立临时会话，**不会立即写入配置库**；按 `Ctrl+S` 后才保存到受管目录，原文件不被修改。需要立即复制入库时，也可以从配置库按 `i` 导入并确认摘要。

### 4.1 Xray 二进制配置

原生校验需要 Xray-core 可执行文件。安装 Xray 后，先在终端确认：

```bash
xray version
```

然后在 XrayForge 配置库按 `,` 打开设置，填写：

| 设置项 | 说明 |
|---|---|
| Xray 可执行文件 | 绝对路径，或 `PATH` 中的命令名（如 `xray`） |
| geoip/geosite 资产目录 | 原生校验读取的资产目录；缺失时校验会提示「环境缺失」 |
| 证书目录 | 可选；缺省时 Xray 以可执行文件所在目录为基准 |

按 `Ctrl+S` 保存并立即探测。启动时若 `PATH` 中能找到 `xray`，设置页会把绝对路径作为建议值，仍需按 `Ctrl+S` 确认。

界面状态含义：

| 状态 | 含义 | 原生校验 |
|---|---|---|
| `可用 (x.y.z)` | 路径有效且版本可解析 | 可用 |
| `未配置` | 路径为空 | 不可用 |
| `路径不存在` | 路径不存在或是目录 | 不可用 |
| `不可执行` | 文件没有执行权限 | 不可用 |
| `不是有效的 Xray` | 可执行，但 `xray version` 输出无法识别 | 不可用 |

原生校验只调用 `xray version` 与 `xray run -test -c <临时文件> -format json`，不会调用不带 `-test` 的 `xray run`，也不会启动服务。

### 4.2 版本对齐

字段规则按 Xray-core **26.12.22** 整理。二进制版本不一致时：

- 显示 `version.binary_mismatch` 提示；
- 字段与语义类 error 降级为 warning，不阻止导出；
- 结构、引用与原生校验结果不降级。

完整规则见 [version-compatibility.md](./version-compatibility.md)。

### 4.3 环境变量

以下环境变量在启动时读取；前三项非空时优先于 `settings.json`：

| 变量 | 作用 |
|---|---|
| `XRAYFORGE_XRAY_BINARY` | Xray 可执行文件路径或命令名 |
| `XRAYFORGE_XRAY_ASSET_DIR` | geoip / geosite 资产目录 |
| `XRAYFORGE_XRAY_CERT_DIR` | 证书目录 |
| `XRAYFORGE_LOG_LEVEL` | 诊断日志级别：`debug` / `info` / `warn` / `error`，默认 `info` |

修改环境变量后需要重启进程。`XRAYFORGE_TEST_XRAY` 仅用于测试，不是运行时配置，见 [test.md](./test.md) §4。

## 5. 数据目录

所有平台统一使用：

```
~/.xrayforge/
```

首次启动会自动创建该目录。目录以 `0700` 创建，配置与元数据文件以 `0600` 创建。内部布局（`configs/`、`trash/`、`logs/`、`settings.json`）见 [design/storage.md](./design/storage.md) §1。

需要隔离或多套数据时，可在启动前改 `HOME`；应用本身没有单独的数据目录开关。

诊断日志写入 `~/.xrayforge/logs/xrayforge.log`，按「当前文件 + 2 个归档」轮转，单文件上限 1 MB，总占用上限约 3 MB，规则见 [architecture.md](./architecture.md) §7.4。

> **数据目录包含明文凭据。** 配置中的密码、UUID、私钥等不会被加密；请限制目录访问权限，备份时按敏感数据处理。

## 6. 升级

1. 退出正在运行的 XrayForge。
2. 备份整个应用数据目录（至少包含 `configs/` 与 `settings.json`）。
3. 用新版本二进制替换旧文件，例如重新执行 `install -m 0755 xrayforge ~/.local/bin/xrayforge`。
4. 运行 `xrayforge --version` 确认版本，再启动并抽查一份配置的加载、校验与导出。

数据目录在升级时不需要重建。当前版本没有自动迁移或回滚工具；跨版本操作前保留备份更稳妥。

> 从 0.1.1 及更早版本升级时，旧数据目录不会自动迁移。旧位置为 macOS `~/Library/Application Support/XrayForge/`、Linux `$XDG_DATA_HOME/xrayforge/`（未设置时为 `~/.local/share/xrayforge/`）；如仍需旧配置，请退出应用后把其中内容移动到 `~/.xrayforge/` 再启动。

## 7. 卸载

```bash
# 删除二进制（按实际安装位置调整）
rm -f ~/.local/bin/xrayforge

# 删除应用数据；这会永久删除受管配置、回收站、日志与设置
rm -rf ~/.xrayforge
```

卸载前如需保留配置，可从数据目录的 `configs/` 中取走 `<id>.json`；这些文件本身就是 Xray 可用的 JSON 配置，不依赖本工具。删除数据目录后，导入来源的外部文件不受影响。

## 8. 非交互校验

部署后可在不启动 TUI 的情况下检查配置：

```bash
xrayforge validate /path/to/config.jsonc                 # 本地校验
xrayforge validate --json /path/to/config.jsonc          # JSON 输出，便于 CI 解析
xrayforge validate --native /path/to/config.jsonc       # 追加 Xray 原生校验
```

退出码：`0` 通过；`1` 配置错误或 `--fail-on-warning` 命中 warning；`2` 用法/读取/内部错误；`3` 原生校验不可用、超时或结果未知。完整参数与 CI 示例见 [usage.md](./usage.md) §11。

`validate` 不写入配置库、不修改源文件，也不初始化日志；适合只读检查与自动化。

## 9. 常见问题

| 现象 | 处理 |
|---|---|
| 启动后显示「终端过小」 | 把终端调整到至少 80×24 |
| 升级后找不到旧配置 | 旧数据目录不会自动迁移，按 §6 的说明手动移动 `configs/` 与 `settings.json` |
| Xray 显示「未配置」或「路径不存在」 | 按 `,` 设置可执行文件路径；先确认 `xray version` 能正常运行 |
| 原生校验提示资产或证书缺失 | 在设置页填写 geoip/geosite 资产目录与证书目录 |
| 导入失败并给出行列位置 | 修正 JSON 语法；本工具不支持 YAML / TOML，也不支持尾逗号与单引号字符串 |
| 导出路径没有扩展名 | 导出对话框会自动补 `.json`；Xray 按扩展名判定格式，建议保留 `.json` / `.jsonc` |
| 目标文件已存在 | 内容相同则不写入；内容不同会要求确认，旧文件备份为 `.bak` |
| 无法写入数据目录 | 检查目录权限；数据目录需要当前用户可写 |
