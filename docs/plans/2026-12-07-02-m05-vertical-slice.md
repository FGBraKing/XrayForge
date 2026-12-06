# B2 · M0.5 垂直切片（技术验证）

> 临时计划，不纳入文档体系。实施完成后删除本文件。
> 对应里程碑：[../roadmap.md](../roadmap.md) 的 M0.5。
> 设计依据：[../architecture.md](../architecture.md)、[../design/domain-model.md](../design/domain-model.md)、[../design/serialization.md](../design/serialization.md)、[../design/validation.md](../design/validation.md)、[../design/xray-integration.md](../design/xray-integration.md)、[../design/storage.md](../design/storage.md)、[../design/tui.md](../design/tui.md)。

## 目标

用一条最小真实链路验证六个高风险假设。**范围严格限定在已核实的字段子集**：vless 入站 + `streamSettings` + 一张表单 + 四级校验 + 原生校验 + 最小存储。

不做规范整理，不碰未核实字段。

## 前置条件

- B1 完成：骨架、依赖、lint、架构测试可用。

## 环境事实

- 本机有 `xray` 26.11.9 → 原生校验可真实运行（`XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray`）。
- `teatest` 不可用（OQ-17）→ 本批次必须给出界面测试方案的结论。

## 步骤（每步独立可验证）

### 1. `jsonx` 最小可用

- scanner：JSONC（`//`、`/* */`、`#`）、字符串与数字的原始字面量、带行列的语法错误。
- 值树：Object（有序键 + 注释）、Array、String、Number、Bool、Null。
- 文本输出：2 空格缩进、UTF-8 原样、末尾换行、不排序键、注释按原位写回。
- 测试：取 3 ~ 5 个 `reference/Xray-examples/*.jsonc` 做往返；字面量保真（`1e2`、`1.0`、`-0`、`\u4e2d`）；字符串内的 `//` 不当注释；非法输入的行列准确。
- 验证：`go test ./internal/jsonx/...`

### 2. `domain` 最小

- `Optional[T]` 三态；`base`（`extra` + `order`）；`RawField`（含 `Invalid`）。
- `TypeSpec` / `FieldSpec` / `MustRegister[T]`（初始化期双向校验）。
- 只声明**键名已核实**的字段：`Inbound`、VLESS 入站 `settings`、`StreamSettings`。
- 约束全部留空（`Verified=false`）；只有确实已核实的才标 `Required`。
- 测试：三态；`extra` 保序；声明表与结构体双向一致。
- 验证：`go test ./internal/domain/...`

### 3. `serialization` 最小

- 反射 + 声明表的 decode / encode。
- 键匹配：精确 → 大小写不敏感 → 未知键进 `extra`；记录原始拼写。
- 结构不符 → `extra` + `Invalid=true`，不返回 error。
- 测试：往返等价（值树深度相等，含注释与键顺序）；`loglevel` / `logLevel` 两种拼写都能绑定并原样写回；未知键；`inbounds` 写成对象；重复键与仅大小写不同的键。
- 验证：`go test ./internal/serialization/...`

### 4. `validation` 前四级最小

- `Issue` / `Severity` / `Source`；`Cursor` 路径遍历；四级骨架（structural / field / semantic / reference）；`redact` 最小实现。
- 必须覆盖：已移除段的不对称触发（`transport` 非空对象才报、`reverse` 非 `null` 即报）、未知协议（error）与未支持协议（不报）的区分、标签引用。
- 测试：每个已实现错误码的正反例；`Issue.Path` 与遍历游标一致。
- 验证：`go test ./internal/validation/...`

### 5. `xray` 最小

- `Probe`（状态机）、`ParseVersion`（首行正则）、`Check`（`run -test -c <file> -format json`）。
- 环境变量白名单，**排除** `XRAY_LOCATION_CONF`；`context` 超时；超时终止进程组；临时目录 0700 / 文件 0600；`defer` 清理。
- 实现 `validation.NativeChecker`，由 `app` 注入（`validation` 不 import `xray`）。
- 测试：假 `xray` 脚本覆盖成功 / 失败 / 超时 / 环境变量白名单 / 清理；真实二进制跑一次（`XRAYFORGE_TEST_XRAY`）。
- 验证：`go test ./internal/xray/...`

### 6. `storage` 最小

- 数据目录解析（macOS `os.UserConfigDir`、Linux `XDG_DATA_HOME`）；原子写；单文件读写；目录 0700、文件 0600。
- **不做**：元数据、回收站、列表、设置（留给 B8）。
- 测试：原子写失败不留半成品；权限；无临时文件残留。
- 验证：`go test ./internal/storage/...`

### 7. `app` 最小

- `AppSession`（`Working` + `Snapshots` + `Dirty`）；打开 / 保存；校验编排（表单时跑 ①~④，`Ctrl+V` 跑全量）；`UserError`（位置 + 原因 + 下一步）。
- 验证：`go test ./internal/app/...`

### 8. `tui` 最小

- 根模型 + 屏幕栈 + 全局按键（`Ctrl+S` / `Ctrl+V` / `Ctrl+P` / `?` / `Ctrl+Q`）。
- 一张**由声明表生成**的表单（huh v2）；一个问题列表（`Enter` 跳转到字段）；`Esc` 保留修改、`u` 还原条目。
- 界面测试用替代方案（见下）。

### 9. 六项风险结论

逐项写结论（是否可行 / 代价 / 是否需改设计），写入 [../roadmap.md](../roadmap.md) 的「M0.5 结论」小节：

1. scanner 能否保住注释、键顺序、键拼写、数字字面量。
2. 反射 + 声明表能否正确处理 `Optional[T]`、切片、指针。
3. huh v2 表单能否由声明表生成；切换协议后能否重建；问题列表能否跳到具体字段。
4. 屏幕栈 / 草稿保留 / `u` 还原 / 三选一的实现成本。
5. Lip Gloss 的中文对齐与终端缩放。
6. 界面测试方案（OQ-17 的结论）。

## 界面测试替代方案（OQ-17）

候选：

- **A**：直接驱动 `Update(msg)` / `View()`（不启动 Program），对输出做 golden 比对。最稳、无依赖。
- **B**：`tea.NewProgram(model, tea.WithInput(...), tea.WithOutput(...))` 在测试里跑真实循环并收集输出。
- **C**：继续调研 Charm 生态是否另有测试包。

本批次需选定一个，写入 [../test.md](../test.md) 与 [../architecture.md](../architecture.md) §1.1；若引入新依赖需先登记 OQ。

## 出口检查

- [ ] 六项风险各有明确结论，且已写入 roadmap
- [ ] `go build ./... && go vet ./... && golangci-lint run && go test -race ./...` 全绿
- [ ] 真实 xray 二进制跑通一次原生校验：临时目录已清理、无残留进程
- [ ] 导入一个带注释的官方示例，导出后注释仍在原位（人工确认）
- [ ] 结论与设计冲突处已提 ADR（**不得就地改设计**）

## 不做

- 不做规范整理（B3 / B4）
- 不碰未核实字段，不给字段编造约束
- 不做元数据 / 回收站 / 列表 / 设置
- 不为「以后要支持」提前抽象

## 完成后

- 更新 roadmap 的「当前状态」与「M0.5 结论」、[../CHANGELOG.md](../../CHANGELOG.md)
- 需要长期保留的结论写入正式文档或 ADR
- 删除本文件，并更新批次总览中 B2 的状态
