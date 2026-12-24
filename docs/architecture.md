# XrayForge 架构设计

> 需求依据：[intent.md](./intent.md)、[spec.md](./spec.md)。
> 详细设计见 [design/](./design/)，重要决策的取舍见 [adr/](./adr/)，事实出处见 [reference.md](./reference.md)。
> 标注约定：**[已核实]** 的事实统一登记在 [reference.md](./reference.md)；未核实或待决策的事项统一登记在 [oq.md](./oq.md)，本文只引用 `OQ-n`。
> 本文对应已确认的决策：技术栈 Go + Bubble Tea（[ADR-0001](./adr/0001-go-bubbletea-stack.md)）；首版只对齐 Xray-core 26.12.22（[ADR-0003](./adr/0003-single-version-alignment.md)）；未列出的顶层段与协议首版只保留不做表单；脚本字段只提供文本编辑；受管配置放应用数据目录。

## 1. 技术选型

### 1.1 结论

| 项 | 选择 | 说明 |
|---|---|---|
| 语言 | Go，`go.mod` 声明 `go 1.27` | 本机 go1.27.4；module path 为 `XrayForge`；不启用 CGO，产出单一静态二进制 |
| TUI | Bubble Tea v2 + Bubbles v2 + Lip Gloss v2 | 表单用 huh v2 |
| JSON | 自写 JSONC scanner + 有序值树 | `internal/jsonx`，**不用** `encoding/json` 解码到结构体（[ADR-0005](./adr/0005-jsonc-ordered-value-tree.md)） |
| 字段声明 | 声明表 `TypeSpec` / `FieldSpec` | 结构体不带 `json` tag（[ADR-0006](./adr/0006-field-spec-single-source.md)） |
| 应用数据目录 | 标准库 | `os.UserHomeDir()`，所有平台统一为 `~/.xrayforge`；不引第三方 |
| 测试 | `go test` + `go-cmp` | 界面测试直接驱动 `Update` / `View`（OQ-17 已关闭） |
| 静态检查 | `go vet` + `golangci-lint` | |
| 分发 | 暂不分发 | 默认不分发，暂不排期（OQ-3） |

**依赖清单**（OQ-1 已批准）

| 类别 | 依赖 |
|---|---|
| 运行时 | `charm.land/bubbletea/v2`、`charm.land/lipgloss/v2`、`charm.land/huh/v2`、`github.com/google/go-cmp`；`charm.land/bubbles/v2` 仅经 huh 间接引入（`go.mod` 为 indirect），本项目不直接 import |
| 开发 | `golangci-lint`；界面测试不引入额外工具，直接驱动 `Update` / `View`（OQ-17 已关闭） |
| 可选（开发期） | `tools/specgen` 独立 module，依赖上游源码（[ADR-0007](./adr/0007-specgen-dev-tool.md)） |

Charm 生态在 2026 年刚完成 v2 迁移，import path 改为 `charm.land/...`、`View()` 返回类型变化。**所有依赖必须精确锁版本**（OQ-7），并按 v2 文档实现，不参考 v1 时代的示例代码。

### 1.2 理由、备选方案与风险

选型理由、备选方案与后果见 [ADR-0001](./adr/0001-go-bubbletea-stack.md)（唯一出处）；技术风险登记在 [spec.md](./spec.md) §8（唯一出处）。本节不重复。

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
| `logging` | 诊断日志的轮转写入；日志级别解析 | 不解析配置；不含业务规则；不 import 任何内部包 |
| `app` | 用例编排：导入、导出、保存、校验、设置；会话状态（当前配置、工作副本、脏标记）；错误转换；装配各层 | 不含渲染逻辑 |
| `tui` | 屏幕栈与控件；把用户操作转为对 `app` 的调用；展示结果 | 不直接读写文件、不直接调用 Xray、不直接操作值树 |

### 2.1 两处刻意的解耦

- **`validation` 不 import `xray`。** `validation` 定义 `NativeChecker` 接口，`xray.Runner` 实现它，由 `app` 注入。原生校验所需的 JSON 文本由 `app` 序列化后传入，因此 `validation` 也不 import `serialization`。
- **`storage` 不 import `validation`。** 元数据里的校验计数由 `app` 以普通整数传入。

## 3. 依赖规则

> 原则见 [development/architecture-rules.md](./development/architecture-rules.md)；本节是包级依赖矩阵。

1. 依赖方向只能自上而下：`tui → app → {domain, serialization, validation, xray, storage}`；入口 `cmd` 只做装配，可依赖 `app`、`tui`、`storage`、`xray`、`logging`。
2. `domain → jsonx`，且只用其**数据模型**（有序键、原始字面量、注释），不调用文本编解码。
3. `serialization → {domain, jsonx}`；`validation → {domain, jsonx}`。
4. `xray`、`storage` 与 `logging` 不 import 任何内部包。
5. 禁止循环依赖，由架构测试断言（见 [test.md](./test.md) §5）。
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
│   ├── logging/
│   │   └── logging.go             # 诊断日志轮转与级别解析
│   ├── app/
│   │   ├── session.go             # AppSession：当前配置、工作副本、脏标记
│   │   ├── config_service.go · settings_service.go · validation_service.go
│   │   ├── templates.go           # 内置模板声明与创建入口
│   │   ├── templates/             # go:embed 的模板 JSONC（官方示例精选脱敏）
│   │   ├── protocol_defaults.go   # 协议默认 settings：仅用于空白新条目
│   │   └── errors.go              # UserError
│   └── tui/
│       ├── app.go                 # 根模型、屏幕栈、全局按键
│       ├── keys.go                # 按键模型（唯一事实来源）
│       ├── template.go            # 新建配置时的空白 / 模板选择屏
│       ├── widgets/               # 标签选择器、端口列表、问题列表等
│       └── screens/               # 各屏幕
├── internal/arch/arch_test.go     # 依赖方向与全局状态检查
├── tools/specgen/                 # 独立 module（ADR-0007，可选）
├── reference/                     # Xray-core 源码与示例，只读，不入库
├── AGENTS.md · CHANGELOG.md
└── docs/
    ├── intent.md · spec.md · architecture.md
    ├── roadmap.md · oq.md · test.md · reference.md · version-compatibility.md
    ├── development/ · adr/ · design/ · legacy/
    └── plans/                     # 临时实施计划，不纳入文档体系，不得被引用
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

领域模型只对齐 26.12.22。版本探测、不一致时的降级规则、升级流程统一见 [version-compatibility.md](./version-compatibility.md)。

### 7.3 应用设置

存放于数据目录的 `settings.json`，只有两项：Xray 二进制路径、Xray 资产目录（可选）。设置文件损坏时回到默认值并提示，不阻止启动。

### 7.4 诊断日志

- 位置：`~/.xrayforge/logs/xrayforge.log`。
- 轮转：当前文件写满 1 MB 时改名为 `.1`，原有归档依次后移；**当前文件 + 2 个归档，共 3 个文件**，最旧的归档被删除，总占用上限约 3 MB（参数已确认，见 OQ-14）。
- 默认级别 `info`；通过环境变量 `XRAYFORGE_LOG_LEVEL` 调整，支持 `debug` / `info` / `warn` / `error`，未知值回退 `info`。
- 日志只记录路径、错误码与状态，不写配置内容或凭据；如需记录自由文本，调用方必须先经过 `validation.redact`。
- 入口顶层捕获 panic：panic 值与 `debug.Stack()` 经 `validation.Redact` 脱敏后写入日志，stderr 只提示日志位置，进程以退出码 1 结束；不把堆栈直接输出到 TUI。

## 8. 不做的事情

- 不引入插件系统、不引入 DI 容器、不引入 ORM。
- 不为「未来多版本」编写迁移代码，只保留元数据位。
- **运行时**不在进程内解析或复用 Xray-core 源码（开发期工具见 ADR-0007）。
- 不实现 YAML / TOML（Xray 支持，但首版不做；导入 `.yaml`/`.toml` 时明确拒绝并说明）。

## 9. 待确认事项

全部开放问题登记在 [oq.md](./oq.md)（唯一出处）。与本文相关的问题均已裁决：日志轮转参数已确认（OQ-14）；其余影响本文的决策见 oq.md §1（module path 用 `XrayForge`、默认不分发、Charm 依赖版本锁定、界面测试方案 OQ-17）。
