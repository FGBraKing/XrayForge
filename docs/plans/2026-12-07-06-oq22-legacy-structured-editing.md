# OQ-22 旧形态结构化编辑 · 实施计划

> 临时实施计划，不纳入文档体系，正式文档不得引用本文件。
> 决策来源：2026-12-07 业主在 [../reviews/2026-12-07-post-0.1.1-review.md](../reviews/2026-12-07-post-0.1.1-review.md) 后的方向选择（OQ-22）。
> 编写日期：2026-12-07。

## 0. 目标与前提

**一句话**：把旧 `settings.vnext[]` / `settings.servers[]` 从「只读未知键 + 整段 JSON 编辑」升级为「结构化列表 + 单项表单」，同时守住无损、顺序、三态与未知字段保留四条契约。

### 0.1 必须先核正的事实

OQ-22 现写「Xray 26.11.9 仍接受旧形态」，与源码和实测冲突：

- `infra/conf/vmess.go:105-114` 的 `VMessOutboundConfig` 只有扁平 `address/port/id/security/...`，没有 `vnext` JSON 键；`infra/conf/vless.go:259-268` 的 `VLessOutboundConfig` 同样是扁平结构。
- `infra/conf/shadowsocks.go:180-187`、`infra/conf/trojan.go:21-27`、`infra/conf/socks.go:67-74` 的出站结构也都没有 `servers` JSON 键。
- 代码里的 `Vnext`（如 `proxy/vless/outbound/config.pb.go:28`、`infra/conf/xray.go:256`）是 **protobuf 内部字段**，由扁平 JSON 在 `Build()` 中构造（`infra/conf/vless.go:368`），不是 JSON 输入形态。
- 真实 `xray run -test` 对 `settings.servers[]` 报 `cannot unmarshal string into ... servers.0.port`（已记录在 [../reference.md](../reference.md) §2）。

因此本方向的准确定位是**旧配置兼容编辑**：让用户看得清、改得动旧配置，而不是让 Xray 接受旧配置。**界面必须显式提示「该形态不被 26.11.9 接受，原生校验会报错」**，不得伪装成受支持协议。

更简的替代方案是提供「旧形态 → 扁平形态」的一键迁移（导入时确认、保留原文备份），它直接解决用户真正想要的「配置能被 Xray 跑起来」。业主已选结构化编辑，本计划按该方向写；C0 保留一次改道裁决机会。

### 0.2 范围

范围内：

- `outbounds[].settings.vnext[]`：VMess / VLESS 旧出站形态。
- `outbounds[].settings.servers[]`：Shadowsocks / Trojan / Socks 旧出站形态。

范围外：

- `dns.servers`：已有 `DNSServerView` + `dnsScreen` + `dnsServerForm`（`internal/tui/segments.go:108-189`、`internal/tui/dns_form.go:10-95`），本次不动。
- `streamSettings` 中 finalmask 的 `servers`（`reference/Xray-core/infra/conf/transport_finalmask.go:161`）：语义完全不同。
- `reverse`、`fallbacks` 等其它未展开结构：继续由 Raw + 原生校验兜底。
- 旧形态的字段合法性：无 26.11.9 源码可依据，字段一律 `Verified=false`，不生成约束规则；字段清单来自官方示例，出处写成示例路径并注明「旧形态，非当前版本规范」。

## 1. 批次

### C0 · 事实核正与设计裁决（先决，未完成不进入 C1）

- **范围**：新增 `TestLegacyFormsRejectedByNativeValidation`（复用 `internal/validation/native_test.go` 的真实二进制夹具），对最小 `vnext` / `servers[]` 配置复跑 `run -test`，固化「可 JSON 解析但 Build 拒绝」的证据；修订 [../oq.md](../oq.md) OQ-22 的错误前提，并同步 [../design/config-spec.md](../design/config-spec.md) M1-2、[../design/validation.md](../design/validation.md) §6；写 ADR 记录本方向的最终裁决，至少回答：
  1. 做「旧配置兼容编辑」还是改做「旧 → 扁平迁移」（更简方案）；
  2. 旧形态字段没有 26.11.9 源码出处时，`FieldSpec.Source` 如何登记（示例路径 + `Verified=false`），是否允许例外于 [../development/config-rules.md](../development/config-rules.md) §1；
  3. 结构化编辑后原生校验必然报错，界面如何呈现（警告横幅 / 校验面板说明），不掩盖错误。
- **退出条件**：ADR 合入且状态为「已接受」；`grep -rn "仍接受旧形态" docs` 无输出；OQ-22 的结论与引用它的 spec/design 文档一致；ADR 中三条裁决均有明确结论。
- **验证命令**：
  ```bash
  grep -rn "仍接受旧形态" docs || true
  grep -rn "OQ-22" docs/spec.md docs/oq.md docs/design/config-spec.md
  XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -run TestLegacyFormsRejectedByNativeValidation ./internal/validation
  ```

### C1 · 域模型、声明表与编解码

- **范围**：新增 `VnextServer` / `ServerEntry`（内嵌 `Base`，字段来自官方示例，全部 `Verified=false`，凭据字段标 `Secret`），在 `internal/domain/settings.go` 注册 `VnextServerSpec` / `ServerEntrySpec`，并在对应出站 spec 增加 `vnext` / `servers`（`ShapeArray`）。复用现有 `decodeStructSlice` / `encodeKnownField` 路径（`internal/serialization/codec.go:243-271,514-540`）；`Settings.Raw`（`codec.go:345-346`）与 `Base.Extra` 兜底必须保留。`MustRegister`（`internal/domain/spec.go:117-175`）要求结构体与声明表原子同步。
- **退出条件**：
  1. 新增 `TestLegacyVnextRoundTrip` / `TestLegacyServersRoundTrip`：含行内注释、乱序键、未知子键、数组元素间注释、null 与空数组的样本解码再编码后值树等价。
  2. `internal/serialization/invariants_test.go:160-175` 的覆盖清单纳入新结构；96 个可解析官方样本往返仍全绿。
  3. 旧形态仍被原生校验判为错误（不因建模而变成「合法」）。
- **验证命令**：
  ```bash
  go test ./internal/domain ./internal/serialization -count=1
  XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/serialization ./internal/validation
  find reference/Xray-examples -name '*.jsonc' | wc -l
  ```

### C2 · 校验与错误呈现

- **范围**：确认 `Verified=false` 不产生字段规则（`internal/validation/fields.go:29-31`）；旧形态元素不进入 `walkKnownStructs` 的数组递归（`walk.go:11-86`）以免误报；保留 `rawShapeRules` 对扁平形态的必填检查（`raw_rules.go:64-81`）；错误路径格式仍为 `outbounds[i].settings.vnext[j].address`（`domain/cursor.go`）；校验面板与表单给出「旧形态不被当前版本接受」的一致提示。
- **退出条件**：正反例测试证明「不误报字段规则」与「原生错误仍可见」同时成立；`TestUnknownFieldViewerReadOnly` 等行为未被破坏；凭据在错误/日志中不出现。
- **验证命令**：
  ```bash
  go test ./internal/validation ./internal/app -count=1
  grep -rn "vnext\|servers" internal/validation/*_test.go
  XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./internal/validation
  ```

### C3 · TUI 专用控件

- **范围**：复用 `entry_list.go` 的列表模式与 `dnsScreen` / `dnsServerForm` 的单项表单模式，提供 `Ctrl+G` 打开旧形态条目列表、Enter 编辑单项、增删与排序；表单字段只读展示「未核实」标记；`e` 整段 JSON 编辑继续保留为兜底；未知子键仍走只读查看器（`tui/screens.go:213-240`），不提供写回入口。
- **退出条件**：模型层测试覆盖进入列表、编辑单项、增删、排序、取消后不落脏标记、`e` 兜底仍可用；`tmux` 120×40 真实终端逐帧走查一次并记录到 [../test.md](../test.md) §7；焦点切换不重置（0.1.1 已修行为不回归）。
- **验证命令**：
  ```bash
  go test ./internal/tui -count=1
  go test -race ./internal/tui
  tmux new-session -d -s xf-oq22 'go run ./cmd/xrayforge'   # 按 test.md §7 逐帧走查
  ```

### C4 · 文档收口与门禁

- **范围**：把 C0 的 ADR 结论回写 [../spec.md](../spec.md) §4.2（CB-20 顺延说明）、[../design/config-spec.md](../design/config-spec.md) M1-2/M1-9、[../design/validation.md](../design/validation.md) §6、[../oq.md](../oq.md) OQ-22（关闭或改为实施状态）、[../roadmap.md](../roadmap.md) §2、[CHANGELOG.md](../../CHANGELOG.md)；删除本计划与上一份临时计划。
- **退出条件**：`docs/test.md` §8 两条一致性检查无输出；全量门禁按 §9.1 全绿；覆盖率按 §9.2 不低于分档门槛；官方样本 98 份逐字节一致（§9.3）；OQ-22 的状态与引用处一致。
- **验证命令**：见 §2。

## 2. 全量验证命令

```bash
# test.md §9.1 全量门禁
go build ./...
go vet ./...
gofmt -l internal cmd
golangci-lint fmt --diff
golangci-lint run
XRAYFORGE_TEST_XRAY=/opt/homebrew/bin/xray go test -race ./...

# test.md §9.2 覆盖率（数字只在 test.md 登记）
go test -cover ./...

# test.md §9.3 官方样本完整性：无 MISSING / DIFF 输出
find reference/Xray-examples -name '*.jsonc' | while read -r f; do
  rel=${f#reference/Xray-examples/}
  copy="internal/serialization/testdata/configs/${rel//\//__}"
  copy="${copy//／/_}"
  [ -f "$copy" ] || { echo "MISSING: $rel"; continue; }
  cmp -s "$f" "$copy" || echo "DIFF: $rel"
done

# test.md §8 文档一致性：均无输出
grep -rnE '\]\([^)]*plans/' docs --include="*.md" | grep -v "^docs/plans/"
grep -rhoE '\]\(\.[^)]+\)' docs --include="*.md" | sed -E 's/^\]\(//; s/\)$//' | sort -u
```

## 3. 风险与取舍

1. **事实前提错误**：OQ-22 的「26.11.9 仍接受旧形态」不成立。若 C0 裁决改为「迁移」，C1~C3 作废并另写计划，避免把工期花在 Xray 不接受的形态上。
2. **字段出处缺失**：26.11.9 源码没有旧形态 JSON 结构，只能按官方示例登记且 `Verified=false`；不可臆造必填/枚举/默认值（[config-rules.md](../development/config-rules.md) §1）。
3. **无损风险**：旧形态从 `Extra` 变为已知字段后，未知子键必须落进元素 `Base.Extra` 并按 `RawOrder` 写回；`Raw` 兜底不可删（[config-rules.md](../development/config-rules.md) §2）。
4. **三态风险**：`[]` / `{}` / `null` / 键不存在不得互相归一化（`config-rules.md` §3），表单「删除最后一项」必须保留原形态语义。
5. **凭据风险**：旧 `servers[]` 含 `password` / `id`，新字段必须标 `Secret`，错误提示与日志脱敏，临时文件 0700/0600（`config-rules.md` §4）。
6. **工作量**：C1~C3 涉及声明表、编解码、校验、TUI 四处与四组契约，属于独立版本目标；不得与 0.1.2 补丁混在同一批提交。

## 4. 完成定义

C0~C4 全部满足各自退出条件；`docs/test.md` §8 与 §9.1~9.3 的命令真实输出贴入收口记录；OQ-22 关闭并在 CHANGELOG 写明用户可见变化；两份临时计划删除。任何一条未达成时，状态写「进行中」并列出未达成项，不得写「已完成」。
