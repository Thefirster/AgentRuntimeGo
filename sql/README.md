# LLM Runtime 存储结构

`表.md` 是当前表结构的基准定义，`schema.mmd` 与其中的 Mermaid ER 图保持一致；`pgsql/001_init.sql` 按同一字段集合实现 PostgreSQL DDL。

本目录分为 PostgreSQL 和 MinIO 两部分：

```text
sql/
  pgsql/
    001_init.sql
  minio/
    README.md
    init-minio.ps1
    init-minio.sh
  schema.mmd
```

## PostgreSQL

`pgsql/001_init.sql` 创建 `llm_runtime` schema 和四张核心表：

- `capability_packages`
- `capability_versions`
- `storage_objects`
- `agui_components`

执行前先确保数据库存在：

```powershell
createdb -h 127.0.0.1 -p 5432 -U postgres llm_runtime
```

然后执行初始化脚本：

```powershell
$env:PGPASSWORD = "<password>"
psql `
  -h 127.0.0.1 `
  -p 5432 `
  -U postgres `
  -d llm_runtime `
  -v ON_ERROR_STOP=1 `
  -f .\pgsql\001_init.sql
```

`ON_ERROR_STOP=1` 用于保证迁移在任何一条语句失败时立即终止。

## MinIO

MinIO 不使用 SQL Schema。`minio` 目录提供 bucket 初始化和对象布局说明：

- Object Lock 和版本控制用于保护不可变对象。
- PostgreSQL 保存 `bucket + object_key + sha256`。
- 不保存会过期的预签名 URL。
- 能力包和 AG-UI 组件共用 `storage_objects` 索引。

## Mermaid

`schema.mmd` 包含 ER 图和中文字段说明，可在支持 Mermaid 的 Markdown 或设计工具中直接打开。
