# Go 代码规范

> 提交前的检查命令见 [test.md](../test.md) §6。

## 1. 包与文件

- 采用 `internal/` 布局；可执行入口在 `cmd/xrayforge`。
- 测试与被测代码同目录（`*_test.go`），样本与 golden 放 `testdata/`。
- 依赖方向遵循 [architecture-rules.md](./architecture-rules.md)；包级依赖矩阵见 [architecture.md](../architecture.md) §3。

## 2. 错误处理

- 可能失败的操作返回 `(T, error)`，不引入 `Result` 包装类型。
- 只读操作（列出、读取、预览）直接返回值，不套错误包装。
- 用 `%w` 包装底层错误，保留类型化错误（不存在 / 无权限 / 空间不足）。
- **不把 panic 当控制流**。唯一例外是初始化期的编程错误（如声明表与结构体不一致），且必须由测试覆盖。
- 结构不符、类型不符等**用户数据问题**一律转成校验 `Issue`，不得 panic、不得中断导入。

## 3. 命名与注释

- 遵循 Go 命名惯例；避免包名与标识符重复（stutter）。
- 导出标识符写文档注释。
- 注释只写 **WHY**（隐藏约束、微妙不变式、针对特定 bug 的 workaround）；不写 WHAT，不引用当前任务或 issue 编号。
- 不写多段式文档字符串；一行短注释优先。

## 4. 依赖

- `go.mod` 精确锁定依赖版本（OQ-7）。
- 新增依赖必须先批准并登记（OQ-1 之后的新增仍需批准）。
- 不启用 CGO；产出单一静态二进制。
- 不引入没有明确需求的抽象。

## 5. 反射

- 反射只允许集中在编解码层（`serialization/codec.go`），因为它是声明表驱动的唯一实现。
- 该层必须有充分测试，且不得 panic（见 §2）。

## 6. 声明表

- 声明表是键名与约束的唯一事实来源（[ADR-0006](../adr/0006-field-spec-single-source.md)）。
- 构造后不可变：字段私有、无 setter。
- `MustRegister` 在包初始化时双向校验声明表与结构体一致。

## 7. 并发

- 外部进程调用（原生校验）用 `context` 控制超时，并在 goroutine 中执行。
- 超时后终止**进程组**，避免子进程残留。
- 共享状态用互斥锁或 channel；`app`、`tui` 的测试加 `-race`。

## 8. 格式与静态检查

- 代码经 `gofmt` / `goimports` 格式化。
- 提交前通过 `go vet` 与 `golangci-lint`。
