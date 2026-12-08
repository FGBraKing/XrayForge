# 详细设计：存储

> 上位文档：[architecture.md](../architecture.md)。需求：spec.md §4.1、N-6。
> 约束：`storage` 不 import 任何内部包（校验计数由 `app` 以整数传入）。

## 1. 目录布局

数据目录按操作系统约定解析，**只用标准库**：

| 系统 | 解析方式 | 位置 |
|---|---|---|
| macOS | `os.UserConfigDir()` | `~/Library/Application Support/XrayForge/` |
| Linux | `$XDG_DATA_HOME`，缺省 `~/.local/share` | `~/.local/share/xrayforge/` |

```
<data_dir>/                     # 权限 0700
├── settings.json
├── logs/                       # 诊断日志，见 architecture.md §7.4
├── configs/
│   ├── <id>.json               # 配置内容，权限 0600
│   └── <id>.meta.json          # 元数据
└── trash/
    └── <id>-<时间戳>.json      # 删除的配置，可恢复
```

`<id>` 是 12 位随机小写字母数字串，由存储层生成。用户可见的是 `name`，可重复、可修改；`id` 不变。

配置文件含明文凭据，因此目录 0700、文件 0600。

## 2. 数据结构

### 2.1 配置文件 `<id>.json`

导出格式的 Xray 配置 JSON。**不掺入任何本工具的元数据**，文件可以直接交给 Xray 使用。

### 2.2 元数据 `<id>.meta.json`

```json
{
  "schema": 1,
  "id": "a1b2c3d4e5f6",
  "name": "server-vless",
  "created_at": "2026-12-07T10:00:00+08:00",
  "modified_at": "2026-12-07T11:30:00+08:00",
  "source_path": "/Users/me/config.json",
  "last_validation": { "at": "…", "error": 0, "warning": 2, "info": 0 }
}
```

| 字段 | 说明 |
|---|---|
| `schema` | 元数据格式版本，用于以后迁移 |
| `name` | 显示名，列表中可重名 |
| `source_path` | 导入来源；新建的为 `null`。仅作记录，不读取 |
| `last_validation` | 最近一次校验的计数快照；只用于列表显示，内容以 `<id>.json` 为准。**由 `app` 传入整数**，`storage` 不依赖 `validation` |

元数据丢失或损坏时，以 `<id>.json` 为准重建一份最小元数据（`name` 取 `id`），不丢弃配置。

## 3. 操作语义

| 操作 | 行为 |
|---|---|
| 创建 | 生成新 `id`，写入空配置与元数据 |
| 导入 | 读取外部文件 → 复制进 `configs/` → 原文件不动、不再访问 |
| 保存 | 覆盖 `<id>.json` 与元数据（原子） |
| 复制 | 读取源配置 → 以新 `id` 写入，`name` 为「<原名> 副本」，用户可随后重命名 |
| 重命名 | 只改元数据的 `name` |
| 删除 | 把两个文件移动到 `trash/`，不真正删除 |
| 导出 | 写到用户指定的任意路径 |
| 列出 | 扫描 `configs/*.json`，**排除 `*.meta.json`**，结合元数据返回摘要 |

> 修订说明：原方案的「扫描 `configs/*.json`」会同时匹配到 `<id>.meta.json`，必须显式排除，并有对应测试。

### 3.1 导出的覆盖规则

1. 目标不存在：直接原子写入。
2. 目标存在且与要导出的内容深度相等：提示「内容相同」，不写。
3. 目标存在且内容不同：弹确认，显示目标文件的修改时间；用户确认后，先把旧文件复制为 `<目标>.bak`（**只保留一份**，同名覆盖；OQ-16 已确认单份够用），再原子替换。

不提供「跳过确认」的全局开关。

**扩展名约束**：Xray 的 `-format auto` 按扩展名判定格式（`core/config.go:82`），导出到非 `.json` / `.jsonc` 路径会导致用户无法直接用 `xray run -c` 启动。因此导出对话框默认补 `.json`，非 `.json` 时给出提示（不阻止）。

### 3.2 导入的失败处理

| 情况 | 处理 |
|---|---|
| 文件不存在 / 无读权限 | 拒绝，提示路径与原因 |
| 语法错误 | 拒绝，提示行列位置；不创建任何文件 |
| 语法正确但结构有问题 | 接受导入，列表显示问题数 |
| 目标存储空间写入失败 | 清理已创建的文件，保持存储目录无残留 |
| 扩展名是 `.yaml` / `.toml` | 拒绝，说明首版只支持 JSON / JSONC |

### 3.3 回收站保留策略

`trash/` 只进不出会无限增长。策略：

- 保留**最近 50 份**，且**不超过 90 天**；超出部分在下次启动时清理（参数已经业主确认，见 OQ-15）。实现按「一次删除」为一份，将 `<base>.json` 与 `<base>.meta.json` 同组计数/删除，而不是按文件个数。
- 设置页提供「清空回收站」（不可逆，需确认）。

## 4. 原子写入

```
write_atomic(path, data []byte, perm):
    tmp = os.CreateTemp(同目录, ".xrayforge-*.tmp")
    chmod(tmp, perm)         # 0600
    write(tmp, data)
    tmp.Sync()
    tmp.Close()
    os.Rename(tmp, path)     # 同一文件系统内的原子替换
    fsync(所在目录)
```

- 临时文件与目标在同一目录，保证 `os.Rename` 是同一文件系统内的原子操作。
- 配置文件与元数据是两个文件，无法一起原子替换。顺序：**先写配置，再写元数据**。若第二步失败，配置已是新内容而元数据是旧的——这只影响显示的修改时间，不影响配置本身，且下次保存会修正。
- 任何异常都删除临时文件（`defer`）。

## 5. 应用设置

`settings.json`：

```json
{
  "schema": 1,
  "xray_binary": "/usr/local/bin/xray",
  "xray_asset_dir": null,
  "xray_cert_dir": null
}
```

| 字段 | 说明 |
|---|---|
| `xray_binary` | Xray 可执行文件路径；`null` 表示未配置 |
| `xray_asset_dir` | geoip / geosite 资产目录；原生校验会读取（见 [xray-integration.md](./xray-integration.md) §5） |
| `xray_cert_dir` | 证书目录；缺省时 Xray 以可执行文件所在目录为基准 |

文件不存在：使用默认值。解析失败：把原文件改名为 `settings.json.corrupt-<时间戳>`，使用默认值并提示用户。设置保存同样使用原子写入。

## 6. 存储层的接口边界

`storage` 提供：`Create / ImportText / Load / Save / SaveWithMeta / Copy / Rename / MoveToTrash / List / ReadMeta / PurgeTrash / EmptyTrash / ExportFile`；设置由独立的 `SettingsStore.Read/Write` 提供。`ID` 固定 12 位小写十六进制，所有读写都校验以避免路径穿越。

以下规则**不在**存储层，而在 `app` 层：

- 导出前是否通过校验。
- 目标存在时的确认流程。
- 删除前的确认。

存储层只负责「安全地做」，不负责「该不该做」。

## 7. 测试

| 测试 | 内容 |
|---|---|
| 原子写 | 写入过程中模拟失败，原文件内容不变，无临时文件残留 |
| 权限 | 数据目录 0700；配置文件 0600 |
| 导入 | 原文件内容与修改时间不变 |
| 列出 | `*.meta.json` 不出现在结果里 |
| 删除 | 文件出现在 `trash/`，`configs/` 中消失 |
| 回收站清理 | 超出 50 份或 90 天的条目被清理，未超出的保留 |
| 元数据损坏 | 配置仍可列出与打开 |
| 设置损坏 | 回到默认值，原文件被保留为 `.corrupt-*` |
| 重复 name | 两个同名配置互不干扰 |
| 导出备份 | 覆盖导出后只存在一份 `.bak` |
