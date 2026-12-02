# MinIO 对象布局

MinIO 不提供 SQL DDL。PostgreSQL 中的 `llm_runtime.storage_objects` 表保存 MinIO 对象的元数据和稳定地址；MinIO 本身保存不可变文件内容。

## Bucket

| Bucket | 用途 |
|---|---|
| `llm-runtime-capabilities` | Skill、Tool、MCP 完整能力包 |
| `llm-runtime-agui` | AG-UI 组件定义、Schema、示例和预览资源 |

初始化脚本默认为新建 bucket 开启 Object Lock 和版本控制，并禁止匿名访问。

## 对象 Key

能力包：

```text
capabilities/<kind>/<tenant_id>/<namespace>/<name>/<version>/<sha256>.tar.zst
```

例如：

```text
capabilities/skill/018f.../company/pdf-report/1.2.0/abcdef....tar.zst
```

AG-UI 组件：

```text
agui/components/<tenant_id>/<surface>/<component_key>/<version>/<sha256>.tar.zst
```

例如：

```text
agui/components/018f.../web-desktop/company.release-risk-card/2.1.0/abcdef....tar.zst
```

对象 Key 中的 SHA-256 使用小写十六进制，并与 `storage_objects.sha256` 一致。已有对象不得覆盖；内容变化必须上传新对象并创建新的版本记录。

## 初始化

Windows PowerShell：

```powershell
$env:MINIO_ACCESS_KEY = "<access-key>"
$env:MINIO_SECRET_KEY = "<secret-key>"
$env:MINIO_ENDPOINT = "http://127.0.0.1:9000"
.\init-minio.ps1
```

Linux/macOS：

```sh
export MINIO_ACCESS_KEY="<access-key>"
export MINIO_SECRET_KEY="<secret-key>"
export MINIO_ENDPOINT="http://127.0.0.1:9000"
sh ./init-minio.sh
```

脚本通过 `mc alias set` 配置本地别名，不把凭据写入项目文件。
