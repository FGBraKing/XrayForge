# XrayForge 架构设计

> 需求依据：[intent.md](./intent.md)、[spec.md](./spec.md)。
> 详细设计见 [design/](./design/)，重要决策的取舍见 [adr/](./adr/)。
> 标注约定与 spec.md 相同：**[已核实]** / **[待核实]** / **[待决策]**。
> 本文对应用户已确认的决策：首版只对齐 Xray-core 26.11.9；未列出的顶层段与协议首版只保留不做表单；脚本字段只提供文本编辑；受管配置放应用数据目录。

## 1. 技术选型

### 1.1 结论

| 项 | 选择 | 说明 |
|---|---|---|
| 语言 | Python ≥ 3.12 | 用 `uv` 管理虚拟环境与依赖 |
| TUI 框架 | Textual | 终端 UI 框架，自带布局系统、按键绑定、屏幕栈、缩放重排 |
| JSON | 标准库 `json` | 保序、区分「缺失」与 `null`，无需第三方库 |
| 应用数据目录 | `platformdirs` | 按 OS 约定解析数据目录 |
| 测试 | `pytest` | 单元与集成测试 |
| 打包 | 暂不打包，`uv run xrayforge` 启动 | 分发方式 **[待决策]** |

`textual`、`platformdirs`、`pytest` 是新增依赖，**加入前需业主确认**（见 §9）。

### 1.2 理由

- **开发效率与 TUI 质量的平衡**：XrayForge 的界面是大量层级表单和列表，需要布局、缩放、焦点管理这些基础能力。Textual 用 CSS 式布局描述界面，缩放由框架处理，正好对应 spec 的 T-7「不硬编码尺寸」；表单类界面用声明式写法，开发成本明显低于逐单元格绘制。
- **无损 JSON 的要求语言无关**：Python 的 `dict` 保持插入顺序，`json` 能区分键缺失与 `null`，满足 N-1、N-2、N-4，不需要额外机制。
- **规范数据即代码**：字段定义（名称、类型、约束、出处）本质是大量结构化数据，Python 声明式写法表达力足够，测试迭代快，适合 M1「逐字段对照源码」这种高频小步验证的工作方式。

### 1.3 备选方案与放弃原因

| 方案 | 优点 | 不采用的原因 |
|---|---|---|
| Rust + Ratatui | 单二进制分发、无运行时依赖 | 布局、表单控件、焦点管理基本靠手写；M1 规范整理与模型迭代成本高；无损 JSON 的样板代码多 |
| Go + Bubble Tea | 可直接 import `xray-core/infra/conf`，在进程内复用上游解析 | 与上游源码强耦合，Xray 小版本升级即可能破坏编译；`infra/conf` 解析时会丢未知字段，与无损要求冲突；Go 的 `encoding/json` 不区分缺失与 `null`，需额外处理。见 [ADR-0004](./adr/0004-native-validation-via-subprocess.md) |
| Node + Ink（React for CLI） | 前端开发者上手快 | 终端表单类应用生态较弱；类型表达与运行时校验需两套工具 |

**风险提示**：Python 方案需要用户有 Python 运行环境，首次启动比单二进制慢。首版接受，分发方式后置决策。

## 2. 架构总览

```
┌──────────────────────────────────────────────────────────┐
│ tui/          表现层：屏幕、控件、按键绑定、渲染            │
└───────────────┬──────────────────────────────────────────┘
                │ 只调用 app 的服务与领域对象
┌───────────────▼──────────────────────────────────────────┐
│ app/          流程层：会话状态、用例编排、命令              │
└───┬────────┬───────────┬───────────┬───────────┬──────────┘
    │        │           │           │           │
┌───▼───┐ ┌──▼──────┐ ┌──▼────────┐ ┌▼─────────┐ ┌▼─────────┐
│domain/│ │seriali- │ │validation/│ │xray/     │ │storage/  │
│配置   │ │zation/  │ │六级校验   │ │二进制集成│ │受管配置、│
│领域模型│ │JSON 编解码│ │统一结果  │ │version、 │ │设置、    │
│       │ │         │ │           │ │run -test │ │原子写入  │
└───────┘ └───┬─────┘ └─────┬─────┘ └──────────┘ └──────────┘
                │           │
                └─────► domain（只读模型与字段元数据）
```

| 层 | 职责 | 明确不做 |
|---|---|---|
| `domain` | 配置领域模型；字段元数据（名称、类型、约束、出处）；未知字段保留；跨对象引用查询 | 不依赖任何其他层；不含 JSON 读写；不含校验规则；不含界面信息 |
| `serialization` | 领域对象 ↔ JSON 值互转；JSON 文本解析与写出；保持顺序、区分缺失与 `null` | 不做校验 |
| `validation` | 六级校验；统一结果模型；凭据脱敏 | 不修改配置；不调用界面 |
| `xray` | Xray 二进制的探测、版本解析、原生校验调用 | 不启动服务；不管理进程 |
| `storage` | 受管配置、元数据、回收站、应用设置的读写；原子写入 | 不决定业务规则（如能否覆盖） |
| `app` | 用例编排：导入、导出、保存、校验、设置二进制；会话状态（当前配置、草稿、脏标记） | 不含渲染逻辑 |
| `tui` | 屏幕与控件；把用户操作转为对 `app` 的调用；展示结果 | 不直接读写文件、不直接调用 Xray、不直接操作 JSON |

## 3. 依赖规则

1. 依赖方向只能自上而下：`tui → app → {domain, serialization, validation, xray, storage}`。
2. `serialization`、`validation` 可以读 `domain` 的对象与字段元数据，不能反向。
3. `domain` 不 import 任何其他层。
4. `xray` 与 `storage` 互不依赖；两者都不依赖 `validation` 的结果模型以外的内容。
5. 禁止循环依赖；测试中加入依赖方向检查（见 [design/testing.md](./design/testing.md)）。
6. **不使用模块级全局可变状态**。会话状态只存在于 `app` 的 `AppSession` 实例中，通过构造函数注入各服务。

## 4. 目录结构

```
XrayForge/
├── pyproject.toml
├── src/xrayforge/
│   ├── __main__.py            # 入口：解析命令行参数，启动 TUI
│   ├── cli.py
│   ├── app/                   # 流程层
│   │   ├── session.py         # AppSession：当前配置、草稿、脏标记
│   │   ├── config_service.py  # 创建/导入/导出/复制/删除/列出
│   │   ├── settings_service.py
│   │   └── validation_service.py
│   ├── domain/                # 领域模型（与 Xray 段一一对应）
│   │   ├── base.py            # 字段声明机制、UNSET、未知字段保留
│   │   ├── types.py           # 端口列表、地址、时长等通用值类型
│   │   ├── config.py          # 顶层 Config
│   │   ├── log.py · api.py · policy.py · stats.py · reverse.py
│   │   ├── inbound/           # Inbound + 各协议 settings
│   │   ├── outbound/          # Outbound + 各协议 settings
│   │   ├── stream.py          # streamSettings、sniffing、mux
│   │   ├── routing.py
│   │   ├── dns.py
│   │   └── refs.py            # 标签索引与引用查询
│   ├── serialization/
│   │   ├── jsonio.py          # 文本解析/写出，带位置的错误
│   │   └── codec.py           # ConfigObject ↔ JSON 值
│   ├── validation/
│   │   ├── model.py           # Issue、Severity、Source
│   │   ├── engine.py          # 管线编排
│   │   ├── structural.py · field.py · semantic.py
│   │   ├── reference.py · version.py
│   │   └── redact.py          # 凭据脱敏
│   ├── xray/
│   │   ├── binary.py          # 路径校验、可用性
│   │   ├── version.py
│   │   └── runner.py          # run -test 调用、超时、清理
│   ├── storage/
│   │   ├── layout.py          # 目录布局
│   │   ├── atomic.py          # 临时文件 + 原子替换
│   │   ├── config_store.py
│   │   └── settings_store.py
│   └── tui/
│       ├── app.py             # Textual App、全局按键绑定、帮助
│       ├── keys.py            # 按键模型（唯一事实来源）
│       ├── navigation.py      # 导航栈与「返回保留草稿」
│       ├── widgets/           # 路径输入、问题列表、标签选择器等
│       └── screens/           # 各屏幕
├── tests/
│   ├── unit/                  # 与 src 结构对应
│   ├── integration/           # storage、xray、序列化往返
│   ├── tui/                   # Textual Pilot 驱动的界面测试
│   ├── fixtures/configs/      # 往返样本（含 Xray-examples 副本）
│   └── arch/                  # 依赖方向检查
├── Xray-core/                 # vendored 源码，只读，作为规范出处
├── Xray-examples/             # 官方示例，只读，作为往返样本
└── docs/
    ├── intent.md · spec.md · architecture.md · development-plan.md
    ├── adr/ · design/ · legacy/
```

`domain` 内协议较多，按入站/出站分目录；其余按段一文件，不再细分。

## 5. 关键数据流

### 5.1 导入

```
外部文件 → serialization.jsonio（语法检查，带位置的错误）
         → serialization.codec（JSON 值 → Config，未知键进 extra）
         → app.config_service（复制进存储，写元数据）
```

导入不做「阻止」级校验：语法错误的文件无法导入；结构正确但语义有问题的配置可以导入，并在列表中标出问题数。

### 5.2 编辑

```
tui 表单 ⇄ 草稿（domain 对象的工作副本）→ 用户确认后提交到 AppSession 的当前配置
```

TUI 始终修改工作副本；`Ctrl+S` 才写入存储。

### 5.3 保存 / 导出

```
当前配置 → validation.engine → 无 error（或用户显式选择「仍然导出」）
         → serialization.codec → JSON 文本 → storage.atomic → 目标文件
```

### 5.4 原生校验

```
当前配置 → JSON 文本 → 私有临时目录中的文件（权限 0600）
         → xray.runner：`<bin> run -test -c <file>`，带超时
         → 解析输出 → 脱敏 → Issue（source = xray）
         → 删除临时文件（finally）
```

## 6. 错误处理原则

| 层 | 做法 |
|---|---|
| `serialization` | 语法错误抛带行列位置的异常；类型不符不抛，交给 `validation` 报告 |
| `validation` | 不抛异常，结果全部通过 `Issue` 列表返回 |
| `xray` | 超时、找不到二进制、无法执行等转换为明确的「原生校验不可用」结果，附原因；不伪装为通过 |
| `storage` | I/O 失败抛特定异常，由 `app` 转为用户可读信息；原子写保证失败不留半成品 |
| `app` | 用例层捕获下层异常，转为 `Result`（成功值或 `UserError`），`tui` 只处理 `Result` |
| `tui` | 每条错误信息包含「位置 + 原因 + 下一步」；不展示堆栈，堆栈写入不含凭据的诊断日志 |

## 7. 横切关注点

### 7.1 凭据保护

- `domain` 字段元数据上有 `secret=True` 标记，清单在 M1 整理规范时确定（N-5）。
- 日志、诊断信息、原生校验输出在输出前一律经过 `validation.redact`。
- 临时配置文件含明文凭据：放在仅本人可读的私有临时目录，校验结束即删除。

### 7.2 配置版本

- 领域模型只对齐 26.11.9。字段元数据保留 `since` / `until` 两个可选属性，首版均为空。
- `xray.version` 探测到与 26.11.9 不同的版本时，`validation.version` 给出 info 级提示，不阻止任何操作。
- 未知字段一律保留，这是面对版本差异的主要防线。

### 7.3 应用设置

存放于数据目录的 `settings.json`，只有两项：Xray 二进制路径、Xray 资产目录（可选）。设置文件损坏时回到默认值并提示，不阻止启动。

## 8. 不做的事情

- 不引入插件系统、不引入 DI 容器、不引入 ORM。
- 不为「未来多版本」编写迁移代码，只保留元数据位。
- 不在进程内解析或复用 Xray-core 源码。
- 不实现 YAML / TOML。

## 9. 待确认事项

| 编号 | 事项 | 建议 |
|---|---|---|
| A-1 | 新增依赖 `textual`、`platformdirs`、`pytest` | 批准后用 `uv add` 加入 |
| A-2 | 分发方式（源码运行 / PyInstaller 单文件 / Homebrew） | 首版源码运行 |
| A-3 | 最低 Python 版本 | 3.12 |
