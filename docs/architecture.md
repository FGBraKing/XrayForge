# XrayForge 架构设计

> 需求依据：[intent.md](./intent.md)、[spec.md](./spec.md)。
> 详细设计见 [design/](./design/)，重要决策的取舍见 [adr/](./adr/)，事实出处见 [reference.md](./reference.md)。
> 标注约定与 spec.md 相同：**[已核实]** / **[待核实]** / **[待决策]**。
> 本文对应已确认的决策：技术栈 Go + Bubble Tea（[ADR-0001](./adr/0001-go-bubbletea-stack.md)）；首版只对齐 Xray-core 26.11.9（[ADR-0003](./adr/0003-single-version-alignment.md)）；未列出的顶层段与协议首版只保留不做表单；脚本字段只提供文本编辑；受管配置放应用数据目录。

## 1. 技术选型

### 1.1 结论

| 项 | 选择 | 说明 |
|---|---|---|
| 语言 | Go，`go.mod` 声明 `go 1.27` | 本机 go1.27.4；不启用 CGO，产出单一静态二进制 |
| TUI | Bubble Tea v2 + Bubbles v2 + Lip Gloss v2 | 表单用 huh v2 |
| JSON | 自写 JSONC scanner + 有序值树 | `internal/jsonx`，**不用** `encoding/json` 解码到结构体（[ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)） |
| 字段声明 | 声明表 `TypeSpec` / `FieldSpec` | 结构体不带 `json` tag（[ADR-0006](./adr/0006-field-spec-single-source.md)） |
| 应用数据目录 | 标准库 | `os.UserConfigDir` / `XDG_DATA_HOME`，不引第三方 |
| 测试 | `go test` + `go-cmp` | 界面测试用 `teatest` |
| 静态检查 | `go vet` + `golangci-lint` | |
| 分发 | 单静态二进制 | 渠道 **[待决策]**（A-2） |

**需业主批准的依赖**

| 类别 | 依赖 |
|---|---|
| 运行时 | `charm.land/bubbletea/v2`、`charm.land/bubbles/v2`、`charm.land/lipgloss/v2`、`charm.land/huh/v2`、`github.com/google/go-cmp` |
| 开发 | `golangci-lint`、`charmbracelet/x/exp/teatest` |
| 可选（开发期） | `tools/specgen` 独立 module，依赖上游源码（[ADR-0007](./adr/0007-specgen-dev-tool.md)） |

Charm 生态在 2026 年刚完成 v2 迁移，import path 改为 `charm.land/...`、`View()` 返回类型变化。**所有依赖必须精确锁版本**，并按 v2 文档实现，不参考 v1 时代的示例代码。

### 1.2 理由

- **单二进制分发**：目标用户是自建节点的个人用户与运维，要求安装语言运行时是真实的采用障碍；这同时消掉了原方案里「分发方式待决策」的悬置问题。
- **无损要求在 Go 里更省力**：`json.Number` 原生保留数字字面量；自写 scanner 顺带解决注释、键顺序、键拼写（[ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)）。官方示例库 98 个配置文件全是 `.jsonc`，注释支持不是可选项。
- **静态类型约束大规模声明表**：本项目最大的资产是「几十个协议 × 上百字段」的声明，编译期保障在这里的价值远高于普通业务代码。
- **测试与工具链**：`go:embed` 打包往返样本；table-driven 测试适合逐字段用例；`context` 处理原生校验超时。

### 1.3 备选方案与放弃原因

| 方案 | 不采用的原因 |
|---|---|
| Python + Textual | 需 Python 运行时、首启慢、分发方式悬置；数字字面量与 JSONC 都要自写钩子；上百字段的声明表缺少编译期保障 |
| Rust + Ratatui | 布局、表单控件、焦点管理基本手写；规范整理阶段迭代成本高；无损 JSON 样板代码多 |
| Go + 进程内复用 `infra/conf` | 与上游强耦合、小版本升级即可能破坏编译、解析丢未知字段（[ADR-0004](./adr/0004-native-validation-via-subprocess.md)） |

### 1.4 风险与缓解

| 风险 | 缓解 |
|---|---|
| TUI 能力需自建（屏幕栈、草稿、模态、问题列表联动） | M0.5 垂直切片必须覆盖这些交互，见 [development-plan.md](./development-plan.md) |
| Charm v2 迁移导致 API 与既有资料不一致 | 锁版本；切片阶段严格按 v2 文档；不复制 v1 示例 |
| 反射编解码层复杂度 | M2 先做 spike；结构问题一律转 `Issue`，不 panic |
| 中文宽字符对齐 | 切片阶段实测，不假定 |

## 2. 架构总览

```
┌──────────────────────────────────────────────────────────┐
│ tui/          表现层：屏幕栈、控件、按键绑定、渲染          │
└───────────────┬──────────────────────────────────────────┘
                │ 只调用 app 的服务与领域对象
┌───────────────▼──────────────────────────────────────────┐
│ app/          流程层：会话状态、用例编排、错误转换          │
└───┬────────┬───────────┬───────────┬───────────┬──────────┘
    │        │           │           │           │
┌───▼───┐ ┌──▼──────┐ ┌──▼────────┐ ┌▼─────────┐ ┌▼─────────┐
│domain/│ │seriali- │ │validation/│ │xray/     │ │storage/  │
│配置   │ │zation/  │ │六级校验   │ │二进制集成│ │受管配置、│
│领域模型│ │编解码   │ │统一结果   │ │version、 │ │设置、    │
│+声明表│ │         │ │           │ │run -test │ │原子写入  │
└───┬───┘ └───┬─────┘ └─────┬─────┘ └──────────┘ └──────────┘
    │         │             │
    └─────────┴──────┬──────┘
                     ▼
              ┌─────────────┐
              │ jsonx/      │  叶子包：JSONC scanner + 有序值树
              └─────────────┘
```

| 层 | 职责 | 明确不做 |
|---|---|---|
| `jsonx` | JSONC 扫描与解析；有序值树；注释与原始数字字面量的保留；带行列的语法错误 | 不依赖任何内部包；不含领域概念 |
| `domain` | 配置领域模型；声明表（键名、约束、出处、是否已核实）；未知键保留；跨对象引用查询 | 不依赖除 `jsonx` 外的任何内部包；不含编解码逻辑；不含校验执行；不含界面信息 |
| `serialization` | 值树 ↔ 领域对象；文本读写（委托 `jsonx`）；键匹配与原始拼写保留 | 不做校验 |
| `validation` | 六级校验；统一结果模型；凭据脱敏 | 不修改配置；不调用界面；不 import `serialization` 与 `xray` |
| `xray` | 二进制的探测、版本解析、原生校验调用 | 不启动服务；不管理进程生命周期；不 import 任何内部包 |
| `storage` | 受管配置、元数据、回收站、应用设置的读写；原子写入 | 不决定业务规则；不 import 任何内部包 |
| `app` | 用例编排：导入、导出、保存、校验、设置；会话状态（当前配置、工作副本、脏标记）；错误转换；装配各层 | 不含渲染逻辑 |
| `tui` | 屏幕栈与控件；把用户操作转为对 `app` 的调用；展示结果 | 不直接读写文件、不直接调用 Xray、不直接操作值树 |

### 2.1 两处刻意的解耦

- **`validation` 不 import `xray`。** `validation` 定义 `NativeChecker` 接口，`xray.Runner` 实现它，由 `app` 注入。原生校验所需的 JSON 文本由 `app` 序列化后传入，因此 `validation` 也不 import `serialization`。
- **`storage` 不 import `validation`。** 元数据里的校验计数由 `app` 以普通整数传入。

## 3. 依赖规则

1. 依赖方向只能自上而下：`tui → app → {domain, serialization, validation, xray, storage}`。
2. `domain → jsonx`，且只用其**数据模型**（有序键、原始字面量、注释），不调用文本编解码。
3. `serialization → {domain, jsonx}`；`validation → {domain, jsonx}`。
4. `xray` 与 `storage` 不 import 任何内部包。
5. 禁止循环依赖，由架构测试断言（见 [design/testing.md](./design/testing.md) §5）。
6. **不使用模块级可变全局状态**。会话状态只存在于 `app.AppSession` 实例中，通过构造函数注入各服务。声明表是包级变量，但必须是不可变值（构造后不可改），由测试断言。

## 4. 目录结构

采用 Go 惯用布局：测试与被测代码同目录（`*_test.go` + `testdata/`），不再使用独立的 `tests/` 树。

```
XrayForge/
├── go.mod · go.sum
├── cmd/xrayforge/main.go          # 入口：解析命令行参数，启动 TUI
├── internal/
│   ├── jsonx/                     # 叶子包
│   │   ├── scanner.go             # JSONC 扫描器（注释、位置）
│   │   ├── value.go               # 有序值树
│   │   └── text.go                # 值树 ↔ 文本
│   ├── domain/
│   │   ├── optional.go            # Optional[T]：未设置 / null / 有值
│   │   ├── spec.go                # TypeSpec / FieldSpec / 注册表
│   │   ├── rawfield.go            # RawField：未知键（含原始拼写与注释）
│   │   ├── types.go               # PortList / Address / StringList / Duration
│   │   ├── config.go              # 顶层 Config
│   │   ├── log.go · api.go · policy.go · stats.go
│   │   ├── inbound/               # Inbound + 各协议 settings
│   │   ├── outbound/              # Outbound + 各协议 settings
│   │   ├── stream.go              # streamSettings、sniffing、mux
│   │   ├── routing.go · dns.go
│   │   └── refs.go                # 标签索引与引用查询
│   ├── serialization/
│   │   ├── codec.go               # 反射 + 声明表
│   │   └── keymatch.go            # 精确优先、大小写不敏感兜底
│   ├── validation/
│   │   ├── model.go               # Issue / Severity / Source
│   │   ├── engine.go              # 管线编排
│   │   ├── structural.go · field.go · semantic.go
│   │   ├── reference.go · version.go · native.go
│   │   └── redact.go              # 凭据脱敏
│   ├── xray/
│   │   ├── binary.go              # 路径校验、可用性
│   │   ├── version.go
│   │   └── runner.go              # run -test 调用、超时、清理
│   ├── storage/
│   │   ├── layout.go              # 目录解析与布局
│   │   ├── atomic.go              # 临时文件 + 原子替换
│   │   ├── config_store.go · settings_store.go
│   ├── app/
│   │   ├── session.go             # AppSession：当前配置、工作副本、脏标记
│   │   ├── config_service.go · settings_service.go · validation_service.go
│   │   └── errors.go              # UserError
│   └── tui/
│       ├── app.go                 # 根模型、屏幕栈、全局按键
│       ├── keys.go                # 按键模型（唯一事实来源）
│       ├── widgets/               # 标签选择器、端口列表、问题列表等
│       └── screens/               # 各屏幕
├── internal/arch/arch_test.go     # 依赖方向与全局状态检查
├── tools/specgen/                 # 独立 module（ADR-0007，可选）
├── reference/                     # Xray-core 源码与示例，只读，不入库
└── docs/
    ├── intent.md · spec.md · architecture.md · development-plan.md
    ├── reference.md · version-compatibility.md
    ├── adr/ · design/ · legacy/
```

`domain` 内协议较多，按入站/出站分目录；其余按段一文件，不再细分。

## 5. 关键数据流

### 5.1 导入

```
外部文件 → jsonx.Parse（JSONC，含注释；语法错误带行列）
         → serialization.codec（值树 → Config，未知键进 extra）
         → app.config_service（复制进存储，写元数据；统计注释数与未支持项）
```

导入不做「阻止」级校验：语法错误的文件无法导入；结构正确但语义有问题的配置可以导入，并在列表中标出问题数。

### 5.2 编辑

```
tui 表单 ⇄ AppSession.working（当前配置的工作副本）
                    └─ 进入表单时为该条目保存一份值树快照，用于「还原此条」
```

TUI 始终修改工作副本；`Ctrl+S` 才写入存储。草稿模型见 [design/tui.md](./design/tui.md) §3。

### 5.3 保存 / 导出

```
工作副本 → validation.engine → 无 error（或用户显式选择「仍然导出」）
         → serialization.codec → 值树 → jsonx 文本
         → storage.atomic → 目标文件
```

### 5.4 原生校验

```
app 序列化当前配置 → JSON 文本
  → validation.engine（注入 NativeChecker）
      → xray.runner：<bin> run -test -c <file> -format json，带 context 超时
      → 解析输出（跳过版本行）→ redact → Issue（source = xray）
      → finally 删除临时目录
```

## 6. 错误处理原则

Go 惯用法：可能失败的操作返回 `(T, error)`，不引入 `Result` 包装类型。

| 层 | 做法 |
|---|---|
| `jsonx` | 语法错误返回 `*SyntaxError{Line, Col, Offset}` |
| `serialization` | 类型不符**不返回 error**：把原值挂到该字段的 `invalid_raw` 槽位，保证不丢，由结构校验报错 |
| `validation` | 不 panic、不返回 error，结果全部通过 `Issue` 列表返回 |
| `xray` | 超时、找不到二进制、无法执行、环境缺失都转换为明确的 `NativeResult`，附原因；不伪装为通过 |
| `storage` | I/O 失败返回包装后的类型化错误（不存在 / 无权限 / 空间不足），由 `app` 转为用户可读信息；原子写保证失败不留半成品 |
| `app` | 用例层捕获下层错误，转为 `*UserError{Path, Cause, Hint}`；**只读操作（列出、读取、预览）直接返回值，不套错误包装** |
| `tui` | 只渲染 `UserError` 与 `Issue`，每条包含「位置 + 原因 + 下一步」；不展示堆栈，堆栈写入已脱敏的诊断日志 |

## 7. 横切关注点

### 7.1 凭据保护

- `domain` 的 `FieldSpec` 上有 `secret` 标记，清单在规范整理时确定（spec N-5）。
- 日志、诊断信息、原生校验输出在输出前一律经过 `validation.redact`。
- 临时配置文件含明文凭据：放在仅本人可读的私有临时目录（目录 0700、文件 0600），校验结束即删除。
- 受管配置文件同样以 0600 创建，数据目录以 0700 创建。

### 7.2 配置版本

领域模型只对齐 26.11.9。版本探测、不一致时的降级规则、升级流程统一见 [version-compatibility.md](./version-compatibility.md)。

### 7.3 应用设置

存放于数据目录的 `settings.json`，只有两项：Xray 二进制路径、Xray 资产目录（可选）。设置文件损坏时回到默认值并提示，不阻止启动。

### 7.4 诊断日志

- 位置：数据目录下的 `logs/xrayforge.log`；单文件轮转（保留 3 份，每份上限 1 MB）。
- 默认级别 `info`；通过环境变量 `XRAYFORGE_LOG_LEVEL` 调整。
- **写入前必须经过 `validation.redact`**；日志中不出现配置内容，只出现路径、错误码与脱敏后的原文。

## 8. 不做的事情

- 不引入插件系统、不引入 DI 容器、不引入 ORM。
- 不为「未来多版本」编写迁移代码，只保留元数据位。
- **运行时**不在进程内解析或复用 Xray-core 源码（开发期工具见 ADR-0007）。
- 不实现 YAML / TOML（Xray 支持，但首版不做；导入 `.yaml`/`.toml` 时明确拒绝并说明）。

## 9. 待确认事项

| 编号 | 事项 | 建议 |
|---|---|---|
| A-1 | 运行时与开发期依赖（§1.1） | 批准后 `go get` 加入并锁版本 |
| A-2 | 分发渠道（GitHub Release 二进制 / Homebrew tap / `go install`） | 首版先出 GitHub Release 二进制 |
| A-3 | module path | `github.com/<账号>/xrayforge`；若不打算发布可用本地路径，但会限制 `go install` |
| A-4 | 最低 Go 版本 | `go 1.27`（与本机一致；`GOTOOLCHAIN=auto` 会自动拉取） |
| A-5 | `reference/` 的上游提交号 | 首次正式克隆时记录到 [reference.md](./reference.md)，是 M1 的前置条件 |
