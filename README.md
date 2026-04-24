# commit2excel

[![Release](https://img.shields.io/github/v/release/ansuns/commit2excel?display_name=tag)](https://github.com/ansuns/commit2excel/releases/latest)
[![Issues](https://img.shields.io/github/issues/ansuns/commit2excel)](https://github.com/ansuns/commit2excel/issues)
[![Stars](https://img.shields.io/github/stars/ansuns/commit2excel?style=social)](https://github.com/ansuns/commit2excel/stargazers)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/github/license/ansuns/commit2excel)](https://github.com/ansuns/commit2excel)

[English README](./README.en.md)

`commit2excel` 是一个 Go 命令行工具，用于批量读取多个 Git/SVN 仓库提交记录，并导出为 Excel 报表（原始明细 + 按人员汇总 + 按仓库汇总）。

## 功能亮点

- 支持 Git 与 SVN 仓库混合采集，失败仓库不阻塞其他仓库导出
- 支持日期范围：`yesterday` / `today` / `all` / `custom`
- 支持作者邮箱、作者姓名过滤（列表内 OR，两个维度均配置时 AND）
- 支持 cron 定时调度，可配置 `run_on_start` 启动即执行一次
- 导出为 `.xlsx`，自动创建目录，文件名带时间戳
- 内置时区数据库（`time/tzdata`），Windows 下使用 IANA 时区更稳定

## 适用场景

- 需要每天自动汇总多个仓库提交，输出给管理或周报系统
- 同时维护 Git 与 SVN 历史项目，希望统一导出格式
- 需要按作者维度快速统计活跃度与提交分布

## 环境要求

- Go `1.22+`（仅源码构建需要）
- 可执行命令 `git`
- 可执行命令 `svn`（仅当你采集 SVN 时需要）

## 安装

### 方式 1：直接下载 Release

- 打开 [Releases](https://github.com/ansuns/commit2excel/releases) 下载对应平台压缩包
- 解压后放置 `config.yaml`，执行 `commit2excel run` 或 `commit2excel schedule`

### 方式 2：从源码构建

macOS / Linux:

```bash
go build -o ./dist/build/macos-linux/commit2excel ./cmd/exporter
```

Windows PowerShell:

```powershell
New-Item -ItemType Directory -Force .\dist\build\windows | Out-Null
go build -o .\dist\build\windows\commit2excel.exe .\cmd\exporter
```

## 快速开始（30 秒）

1) 复制示例配置

macOS / Linux:

```bash
cp ./configs/config.example.yaml ./config.yaml
```

Windows PowerShell:

```powershell
Copy-Item .\configs\config.example.yaml .\config.yaml -Force
```

2) 修改 `config.yaml` 中的 `repositories[*].path` 与 `export.output_dir`

3) 执行一次导出

```bash
./commit2excel run -c ./config.yaml
```

Windows PowerShell:

```powershell
.\commit2excel.exe run -c .\config.yaml
```

4) 检查输出目录中的文件，例如 `commit_export_20260423_090001.xlsx`

> 注意：若过滤后记录数为 0，程序会提示 `no records to export`，并且不会生成 Excel 文件。

## 命令与参数

### `run`：立即导出一次

```bash
commit2excel run [flags]
```

常用参数：

- `-c, --config`：配置文件路径（默认 `config.yaml`）
- `--date-range`：覆盖日期范围（`yesterday|today|all|custom`）
- `--start`：自定义开始日期（`YYYY-MM-DD`，配合 `custom`）
- `--end`：自定义结束日期（`YYYY-MM-DD`，配合 `custom`）
- `--emails`：覆盖邮箱过滤（逗号分隔）
- `--names`：覆盖姓名过滤（逗号分隔）
- `--output-dir`：覆盖导出目录

示例：

```bash
commit2excel run -c ./config.yaml --date-range yesterday
commit2excel run -c ./config.yaml --date-range custom --start 2026-04-01 --end 2026-04-23
commit2excel run -c ./config.yaml --emails "alice@example.com,bob@example.com" --names "Alice,Bob"
```

### `schedule`：启动定时调度

```bash
commit2excel schedule -c ./config.yaml
```

说明：

- 必须在配置中设置 `scheduler.enabled: true`，否则命令会直接报错
- 可通过 `scheduler.run_on_start: true` 让程序启动后先执行一次，再进入 cron 调度

## 配置说明

默认配置文件路径：项目根目录 `config.yaml`（可用 `-c` 覆盖）。

### `export`

- `output_dir`：导出目录（必填，不存在会自动创建）
- `date_range`：`yesterday|today|all|custom`，默认 `yesterday`
- `custom_start` / `custom_end`：仅 `custom` 生效，格式 `YYYY-MM-DD`

日期范围语义：

- `yesterday`：昨天 `00:00:00` 到 `23:59:59`
- `today`：今天 `00:00:00` 到命令运行时刻（不是当天结束）
- `all`：不限时间
- `custom`：`custom_start` 到 `custom_end` 的全天范围

### `filter`

- `author_emails`：邮箱过滤列表，大小写不敏感
- `author_names`：姓名过滤列表，大小写不敏感

逻辑规则：

- 列表内部是 OR（任一命中即通过）
- 两个维度均配置时是 AND
- 空列表表示该维度不过滤

### `scheduler`

- `enabled`：是否启用定时调度
- `cron`：标准 5 段 cron，默认 `0 9 * * *`
- `timezone`：IANA 时区（如 `Asia/Shanghai`），默认 `Local`
- `run_on_start`：程序启动后立即执行一次（常用于调试）

### `repositories`

- `name`：仓库展示名（必填）
- `type`：`git` 或 `svn`（必填，建议小写）
- `path`：本地路径或 SVN URL（必填）
- `branch`：仅 Git 生效；为空时按当前仓库 `HEAD` 历史读取
- `update_before_read`：`true` 时读取前先执行更新（Git: `git pull`，SVN: `svn update`）；失败仅告警并继续读取本地历史
- `enabled`：`false` 时跳过该仓库

## 输出说明

- 导出文件名格式：`commit_export_YYYYMMDD_hhmmss.xlsx`
- 工作表：
  - `原始数据`
  - `按人员汇总`
  - `按仓库汇总`
- 程序会打印仓库摘要，显示每个仓库的成功/失败状态
- 若部分仓库失败，只要存在可用记录，仍会继续导出

## 已知行为说明

- SVN 日志通常无邮箱；若配置了非空 `author_emails`，SVN 记录通常会被过滤掉
- Git 记录中的“变更文件数”当前未统计，导出值通常为 `0`
- `repositories[*].branch` 写入的是采集时传入值，不代表每条提交真实分支归属
- `repositories[*].update_before_read` 开启后，若 `git pull` / `svn update` 失败，只记录告警，不会中断本次导出

## 常见问题（FAQ）

### 1) `config: ...` 报错

请优先检查：

- `config.yaml` 路径是否正确
- YAML 缩进与字段名是否正确
- `export.output_dir`、`repositories[*].name/type/path` 是否填写完整

### 2) 运行 `schedule` 直接失败

确认配置里已设置：

```yaml
scheduler:
  enabled: true
```

### 3) 为什么今天同一配置跑两次结果不同？

`today` 的结束时间是“命令执行时刻”，随着时间推进结果会变化。

### 4) 为什么没有导出文件？

常见原因：

- 所有仓库读取失败
- 过滤条件过严导致 0 条记录（此时程序不会生成 Excel）

### 5) `git` / `svn` 命令找不到

请先安装对应工具，并确保命令在系统 `PATH` 中可执行。

### 6) 开启 `update_before_read` 后更新失败会怎样？

程序会打印告警日志，并继续使用本地现有历史执行导出，不会导致整次任务直接退出。

## 开发与发布（可选）

PowerShell 下可通过以下方式交叉编译：

```powershell
$env:CGO_ENABLED='0'

$env:GOOS='darwin';  $env:GOARCH='amd64'
go build -o .\dist\build\macos\commit2excel .\cmd\exporter

$env:GOOS='darwin';  $env:GOARCH='arm64'
go build -o .\dist\build\macos-arm64\commit2excel .\cmd\exporter

$env:GOOS='windows'; $env:GOARCH='amd64'
go build -o .\dist\build\windows\commit2excel.exe .\cmd\exporter
```

## 贡献

欢迎通过 [Issues](https://github.com/ansuns/commit2excel/issues) 反馈问题或建议。

## 许可证

本项目基于 [MIT License](./LICENSE) 开源发布。
