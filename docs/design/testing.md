# 详细设计：测试策略

> 上位文档：[architecture.md](../architecture.md)。需求：spec.md §6。工具：`pytest`。

## 1. 分层

| 层 | 目录 | 依赖外部资源 | 运行成本 |
|---|---|---|---|
| 单元 | `tests/unit/` | 无 | 快，每次改动必跑 |
| 集成 | `tests/integration/` | 临时目录、假 `xray` 脚本；真实二进制可选 | 中 |
| 界面 | `tests/tui/` | 无（Pilot 驱动，不需要真实终端） | 中 |
| 架构 | `tests/arch/` | 无 | 快 |

## 2. 各模块必须覆盖的行为

| 模块 | 必测内容 |
|---|---|
| `domain` | `UNSET` / `null` / 空值三态；`extra` 保留；通用值类型的多种原始形态 |
| `serialization` | 往返等价（domain-model.md §7 不变式 1–5）；带位置的语法错误；结构不符时原值不丢 |
| `validation` | 每个错误码的正反例；未核实字段不产生规则；路径准确；脱敏 |
| `xray` | 版本解析；状态判定；成功 / 失败 / 超时；清理 |
| `storage` | 原子写失败不留半成品；权限；回收站；元数据与设置损坏的恢复 |
| `app` | 每个用例的成功路径与每种失败路径 |
| `tui` | tui.md §8 |

## 3. 往返样本库

`tests/fixtures/configs/` 的来源与要求：

| 来源 | 作用 |
|---|---|
| `Xray-examples/` 中每个示例的 `config.json` 副本 | 真实世界配置的往返 |
| `Xray-core/infra/conf/*_test.go` 中的配置片段 | 覆盖源码自己测试的边界情况 |
| 手工构造 | 三态、未知字段、未支持协议、已移除的 `transport`、深层嵌套、空数组 |

往返测试对样本库全量参数化执行：`decode → encode → decode`，断言与第一次 `decode` 深度相等。

复制示例时只取 JSON 文件，不改内容；样本中的凭据是示例自带的公开值。

## 4. 依赖 Xray 二进制的测试

- 用环境变量 `XRAYFORGE_TEST_XRAY` 指定二进制；未设置则 `pytest.skip`，跳过原因写明。
- 跳过不算通过。完成报告中必须写明「原生校验集成测试：已跳过（未设置二进制）」。
- 假 `xray` 脚本（`tests/fixtures/fakebin/`）覆盖不依赖真实二进制的所有分支。

## 5. 架构约束测试

`tests/arch/test_dependencies.py` 静态解析 `src/xrayforge` 的 import：

| 规则 | 断言 |
|---|---|
| `domain` 独立 | `domain` 不 import `serialization`、`validation`、`xray`、`storage`、`app`、`tui` |
| 方向 | `serialization`、`validation` 不 import `app`、`tui`；`xray`、`storage` 不 import `app`、`tui`、彼此 |
| 表现层隔离 | `tui` 不 import `storage`、`xray`、`serialization` |
| 无循环 | 模块依赖图无环 |
| 无全局可变状态 | `app`、`domain` 中不出现模块级的 `dict` / `list` 字面量赋值（常量用 `Final` + 不可变类型） |

## 6. 何时跑什么

| 改动 | 最小检查 |
|---|---|
| 单个领域模型 | 该模型的单元测试 + 往返样本库 |
| 校验规则 | `tests/unit/validation/` |
| TUI | `tests/tui/` 中对应屏幕 |
| 公共基础设施（`domain/base.py`、`serialization/codec.py`、`storage/atomic.py`） | 全量 |

提交前：`uv run pytest`（全量）+ `uv run ruff check` + `uv run mypy src`。后两者依赖 `ruff`、`mypy`，属开发依赖，需业主确认后加入。

## 7. 手工验证清单

自动化测试不能覆盖的部分，每个里程碑结束时人工走查并在完成报告中记录结果：

- [ ] 真实终端中键盘导航符合按键模型
- [ ] 终端缩放过程中与缩放后布局正确
- [ ] 单色配色方案下信息完整
- [ ] 中文标签对齐正确
- [ ] 有未保存修改时退出，三选一行为正确
- [ ] 用真实 Xray 二进制跑一次原生校验，临时目录已清理
