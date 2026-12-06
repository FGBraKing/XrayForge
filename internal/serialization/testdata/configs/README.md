# 往返样本库

本目录的 `*.jsonc` 复制自 `reference/Xray-examples`（26.11.9 获取日期 2026-12-07），
将原相对路径中的目录分隔符替换为 `__` 以保留场景身份；全角 `／` 替换为 `_` 以满足 `go:embed` 文件名限制。文件内容未改。

测试通过 `go:embed` 使用这些副本，不依赖本机 `reference/` 是否存在。
其中两个文件含上游遗留的尾逗号，Xray 26.11.9 也拒绝；`testdata/invalid/` 记录语法反例。
样本口径见 `docs/reference.md` §2。
