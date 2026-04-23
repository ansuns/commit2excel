# commit2excel

`commit2excel` 是一个 Go 命令行工具，用于批量读取多个 Git/SVN 仓库的提交记录，并导出为 Excel 报表。

## 功能概览

- 支持 Git 与 SVN 仓库混合采集
- 支持按日期范围导出（`yesterday` / `today` / `all` / `custom`）
- 支持按作者邮箱和姓名过滤
- 支持定时任务（cron）自动导出
- 导出为 `.xlsx` 文件，便于统计和归档

## 环境要求

- Go 1.22+
- 可执行命令 `git`
- 可执行命令 `svn`（仅在你需要读取 SVN 时）

## 快速开始

1. 安装依赖

```bash
go mod tidy
```

2. 构建程序

```bash
go build -o commit2excel ./cmd/exporter
```

Windows PowerShell 可执行：

```powershell
.\commit2excel.exe run
```

## 配置文件

默认配置文件路径为项目根目录下的 `config.yaml`（可通过 `--config` 覆盖）。

1. 复制示例配置：

```bash
cp configs/config.example.yaml config.yaml
```

Windows PowerShell：

```powershell
Copy-Item .\configs\config.example.yaml .\config.yaml
```

2. 按实际仓库路径和导出需求修改 `config.yaml`。

核心字段说明：

- `export.output_dir`：Excel 导出目录
- `export.date_range`：`yesterday` / `today` / `all` / `custom`
- `export.custom_start`、`export.custom_end`：当 `date_range=custom` 时生效，格式 `YYYY-MM-DD`
- `filter.author_emails`：邮箱过滤列表
- `filter.author_names`：姓名过滤列表
- `scheduler.enabled`：是否启用定时任务
- `scheduler.cron`：5 段 cron 表达式
- `scheduler.timezone`：IANA 时区，如 `Asia/Shanghai`
- `repositories`：仓库列表（`type` 支持 `git` / `svn`）

## 使用方法

### 立即执行一次导出

```bash
./commit2excel run
```

指定配置文件：

```bash
./commit2excel run --config ./config.yaml
```

覆盖日期范围：

```bash
./commit2excel run --date-range yesterday
./commit2excel run --date-range custom --start 2026-04-01 --end 2026-04-23
```

覆盖过滤条件：

```bash
./commit2excel run --emails "alice@example.com,bob@example.com"
./commit2excel run --names "Alice,Bob"
```

覆盖导出目录：

```bash
./commit2excel run --output-dir "./exports"
```

### 启动定时任务

```bash
./commit2excel schedule
```

指定配置文件：

```bash
./commit2excel schedule --config ./config.yaml
```

## 过滤规则

- `author_emails` 列表内部是 OR（任意命中即通过）
- `author_names` 列表内部是 OR（任意命中即通过）
- 两个条件之间是 AND（两者都配置时必须同时满足）
- 两个列表都为空时不过滤，导出所有提交

注意：SVN 日志通常不包含邮箱，因此 SVN 记录的 `author_email` 可能为空。

## 输出结果

- 输出文件由程序写入 `export.output_dir` 指定目录
- 文件名包含时间戳（例如 `commit_export_20260423_090001.xlsx`）
- 当目录不存在时，程序会自动创建目录

## 常见问题

- 报错 `config: ...`：请确认 `config.yaml` 路径与 YAML 格式正确
- 报错仓库不可读：请确认对应 `path` 存在且有访问权限
- 报错 `git`/`svn` 不存在：请先安装并加入系统 `PATH`
