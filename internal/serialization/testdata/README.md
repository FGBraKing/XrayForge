# 协议正例样本

本目录由 `internal/serialization` 的 `TestProtocolPositiveExamples` 使用。

`protocols.jsonc` 是测试数据，不是 XrayForge 的正式配置：按 `kind` / `protocol` / `source` 组织，
每个 `value` 是从 `reference/Xray-examples` 的真实配置中抽取的入站或出站条目。
抽取只复制 JSON 值与注释，不改写字段；示例中的凭据是上游公开的示例值。

这些正例只证明「该写法存在且能无损往返」，不据此推断约束。约束出处见各 `FieldSpec.Source`。
