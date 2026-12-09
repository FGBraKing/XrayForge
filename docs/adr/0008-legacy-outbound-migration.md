# ADR-0008：旧出站形态提供「旧 → 扁平」迁移，不做结构化编辑

- 状态：已接受
- 日期：2026-12-08

## 背景

OQ-22 原计划把 `outbounds[].settings.vnext[]` / `settings.servers[]` 升级为结构化列表。原实施计划的前提是「26.11.9 仍接受旧形态」需纠正，但 2026-12-08 的真实二进制实测给出更细的结论：

- `reference/Xray-core` 源码快照（取自 `https://github.com/XTLS/Xray-core.git`，删除 `.git`，版本 26.11.9，见 [reference.md](../reference.md) §1）的出站结构**只有扁平字段**：`infra/conf/vmess.go:105-114`、`infra/conf/vless.go:259-272`、`infra/conf/shadowsocks.go:180-187`、`infra/conf/trojan.go:21-27`、`infra/conf/socks.go:68-75`；没有 `vnext` / `servers` JSON 键。代码里的 `Vnext`（`infra/conf/vless.go:368`）是 protobuf 内部字段，由扁平 JSON 构造。
- 本机 26.11.9 二进制**仍兼容**数字端口的旧形态；官方样本 `Shadowsocks-TCP/client.jsonc` 被拒的直接原因是 `port` 为字符串，报错 `cannot unmarshal string into ... servers.0.port`。两项均由 `internal/xray/runner_test.go` 的 `TestLegacyOutboundFormsNativeStatus` 固化。
- 结论：旧形态不是「必然报错」，而是「源码未规范、仅二进制兼容」。依赖未文档化的兼容有未来升级风险，且无法进入结构化表单。

业主在 2026-12-07 评审后选择**不做**旧形态结构化编辑，改为一键迁移；本 ADR 记录该改道。

## 决策

1. **做迁移，不做旧形态结构化编辑**：用户在出站协议表单按 `Ctrl+K`，先看到迁移后的 settings JSON 预览；`Ctrl+S` 应用，`Esc` 取消。应用后可用条目列表的 `u` 还原到迁移前快照。导入仍保持无损原样，不自动迁移。
2. **映射只取自源码扁平结构，不臆造字段**：`vnext[0]` 与 `servers[0]`（含 `vnext[0].users[0]` 与 SOCKS 的 `servers[0].users[0]`）展开到顶层，允许键按协议取自上述五个结构体的 `json` tag（含 VMess/VLESS 的 `multiplex`）。VLESS 缺少 `encryption` 时补 `"none"`，依据是 `infra/conf/vless.go:358-362` 明确要求每个用户设置；该项在预览中显式列出。
3. **安全边界**：数组必须是恰好一个元素对象；目标扁平键已存在则中止；未映射的子键不删除，提升到 settings 顶层并在预览中告警（它们不会被 26.11.9 识别，但满足无损契约）；错误消息只列键名，不输出值。全过程不把旧形态标记成「受支持协议」。
4. **界面呈现**：预览标题标注「旧 → 扁平迁移」，说明旧形态不在当前源码结构中、迁移以源码为准；应用后提示可用 `u` 还原。原生校验仍按真实结果呈现，不掩盖旧形态当前可被二进制接受的事实。

## 备选方案

| 方案 | 不采用的原因 |
|---|---|
| 旧形态结构化列表 + 单项表单（原计划） | 业主已改道；源码无对应 JSON 字段，等于为未规范形态建模型，牵动声明表/编解码/无损契约 |
| 保持现状（只按 `e` 编辑完整 JSON） | 用户仍要面对未文档化形态，且无法进入结构化表单 |
| 导入时自动迁移 | 导入契约是无损、不归一化；自动改写会破坏该契约，改为用户显式触发 |

## 后果

- 正面：迁移产物对齐源码扁平结构，可用结构化表单继续编辑；预览 + 快照构成确认与回退路径；未知子键不丢失。
- 负面：迁移只覆盖五种协议、单服务器出站；多服务器旧配置需用户自行拆成多个出站并配 balancer。源码快照与发行二进制的兼容差异由 ADR 与测试记录，不能靠「版本一致」推断行为一致。
- 需要在 `reference.md`、`spec.md`、`design/config-spec.md`、`design/validation.md`、`oq.md`、`roadmap.md`、`CHANGELOG.md` 同步结论；真实终端 `Ctrl+K` 走查登记到 `test.md`。
