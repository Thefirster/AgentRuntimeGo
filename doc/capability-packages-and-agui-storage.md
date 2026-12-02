# Capability Package 与 AG-UI 存储设计

可以把三者统一理解为三种 **Capability Package**，但它们的运行语义不同：

- Skill 是渐进加载的说明和知识资产。
- Tool 是可执行能力。
- MCP 是外部能力连接及其协议界面。
- AG-UI 是运行过程产生的事件流；与它绑定的前端 Surface Catalog 描述当前界面能够使用哪些组件以及如何使用，同样属于运行数据，不属于能力包。

## Skill 的形态

建议的结构：

```text
pdf-report/
  skill.yaml
  SKILL.md
  references/
    report-style.md
    checklist.md
  assets/
    template.html
  scripts/
    render_report.py
```

`skill.yaml` 只负责运行时管理：

```yaml
apiVersion: runtime.example/v1
kind: Skill

metadata:
  namespace: company
  name: pdf-report
  version: 1.2.0
  description: Generate PDF reports from structured data.
  license: Apache-2.0
  source: git+https://github.com/company/skills.git#pdf-report

spec:
  entry: SKILL.md
  compatibility:
    runtime: ">=0.1.0"

  permissions:
    filesystem:
      read:
        - workspace/**
      write:
        - workspace/output/**

  bundledScripts:
    render_report:
      entry: scripts/render_report.py
      runtime: python3
      permissions:
        network: []
```

`SKILL.md` 是模型真正读取的内容：

```markdown
---
name: pdf-report
description: Use when the user needs a polished PDF report.
---

# PDF Report

## Workflow

1. Read the user's input files.
2. Apply `references/report-style.md`.
3. Generate output using the `render_report` tool.
4. Verify that the PDF exists and is non-empty.

## Output

Place generated files under `workspace/output/`.
```

设计上需要注意：

- 启动时只解析 `skill.yaml` 和 `SKILL.md` 的 frontmatter。
- Agent 选中 skill 后才加载完整 `SKILL.md`。
- `references/` 和 `assets/` 按需读取。
- `scripts/` 中的脚本不能因为文件存在就自动执行，必须包装成工具并经过权限检查。
- Skill 版本不可变，修改后生成新版本。

存储方式：

- 包内容打成 `package.tar.zst` 放 MinIO。
- PostgreSQL 保存版本、文件清单、哈希、权限、依赖、来源和信任状态。

## Tool 的形态

一个 Tool 包建议是这样：

```text
render-report/
  tool.yaml
  input.schema.json
  output.schema.json
  main.py
  requirements.txt
```

`tool.yaml` 示例：

```yaml
apiVersion: runtime.example/v1
kind: Tool

metadata:
  namespace: company
  name: render_report
  version: 0.4.1
  description: Render structured data into a PDF report.

spec:
  inputSchema: input.schema.json
  outputSchema: output.schema.json

  executor:
    type: process
    command:
      - python3
      - main.py
    environment:
      PYTHONUNBUFFERED: "1"

  runtime:
    timeoutSeconds: 120
    maxOutputBytes: 10485760

  permissions:
    filesystem:
      read:
        - workspace/input/**
      write:
        - workspace/output/**
    network: []

  approval:
    required: false

  annotations:
    readOnlyHint: false
    destructiveHint: false
    idempotentHint: false
```

输入 schema：

```json
{
  "type": "object",
  "required": ["source"],
  "properties": {
    "source": {
      "type": "string",
      "description": "Path to structured input data."
    },
    "title": {
      "type": "string"
    }
  },
  "additionalProperties": false
}
```

Tool 需要分为两类执行器：

```yaml
executor:
  type: builtin
  handler: workspace.read_file
```

```yaml
executor:
  type: process
  command: ["node", "dist/index.js"]
```

还可以扩展 `container` 和 `remote`，但底层都通过同一个 Tool Gateway 调用。

需要保存的工具数据：

- Tool manifest 和版本
- JSON Schema
- 执行器类型
- 代码包和依赖
- 文件、网络、秘密、进程权限
- 超时、输出大小限制
- 信任级别和签名
- 每次调用的参数、结果引用、退出码和错误

## MCP 的形态

MCP 更像一份“连接定义”，不一定包含业务代码。

远程 MCP Server：

```text
github/
  mcp.yaml
```

```yaml
apiVersion: runtime.example/v1
kind: MCPServer

metadata:
  namespace: company
  name: github
  version: 2026.11.1
  description: GitHub issue and pull request access.

spec:
  transport:
    type: streamable-http
    url: https://mcp.example.com/github
    headers:
      Authorization:
        secretRef: vault://projects/demo/github-token

  protocol:
    requestedVersion: "2025-06-18"

  discovery:
    toolAllowlist:
      - search_issues
      - get_pull_request
      - list_pull_request_files
    resourceAllowlist:
      - github://repos/company/*
    promptAllowlist: []

  policy:
    trustLevel: verified
    defaultApproval: never
    writeToolsRequireApproval: true

  limits:
    connectTimeoutSeconds: 15
    requestTimeoutSeconds: 60
    maxResultBytes: 5242880
```

本地 stdio MCP Server：

```text
mcp-filesystem/
  mcp.yaml
  package.json
  src/
    server.ts
```

```yaml
apiVersion: runtime.example/v1
kind: MCPServer

metadata:
  namespace: company
  name: filesystem
  version: 1.0.0

spec:
  transport:
    type: stdio
    command: ["node", "server.js"]
    environment:
      WORKSPACE_ROOT:
        value: "${workspace.root}"

  discovery:
    toolAllowlist:
      - read_file
      - list_directory
    resourceAllowlist: []

  policy:
    trustLevel: local
    defaultApproval: on-write
```

MCP Server 实际暴露的工具是运行时发现的，不在 `mcp.yaml` 中重复定义。推荐保存一份“发现快照”，否则远程服务升级后，历史运行会失去当时的工具 JSON Schema。

需要保存：

```text
mcp_servers
mcp_server_versions
mcp_tool_snapshots
mcp_resource_snapshots
mcp_prompt_snapshots
```

每次发现结果记录：

- Server 版本或 endpoint
- MCP 协议版本
- 发现时间
- 工具名称和 JSON Schema
- Resource URI 模板
- 内容哈希
- 是否在本次运行中被锁定

连接、socket、进程 PID、内存请求队列不持久化。

MCP 工具进入运行时后要加命名空间：

```text
github.search_issues
github.get_pull_request
filesystem.read_file
```

## 三者共享的能力记录

建议 PostgreSQL 使用统一的包表，避免产生三套完全不同的管理逻辑：

```text
capability_packages
```

```text
id
kind                -- skill | tool | mcp
namespace
name
created_at
```

```text
capability_versions
```

```text
id
package_id
version
status              -- draft | validated | active | revoked
manifest_json
content_sha256
object_key
trust_level
source
signature
created_by
created_at
```

```text
capability_files
```

```text
version_id
path
size
sha256
mime_type
mode
```

包本体统一放：

```text
s3://capabilities/<kind>/<namespace>/<name>/<version>/package.tar.zst
```

Agent 绑定能力和具体版本：

```text
agent_capability_bindings
```

```text
agent_version_id
capability_version_id
enabled
configuration_json
```

运行时再通过锁文件解析为不可变快照。

## AG-UI 的形态

AG-UI 是运行过程产生的事件协议，不是能力包。但为了让 Agent Runtime 知道当前前端能够呈现什么，还需要维护一份与 AG-UI 绑定的前端 Surface Catalog。

因此 AG-UI 的数据应分成三部分：

- Surface Catalog：前端可用组件、组件使用要求和交互契约。
- Render Instance：Agent 本次希望呈现的具体组件、版本和数据。
- Event Stream：Run、Message、Tool Call、State、渲染和用户操作等交互事件。

Runtime 保存组件契约，但不加载前端组件实现。组件代码仍由前端构建、发布和缓存；运行时只根据组件 ID、版本和 Schema 生成事件。

### UI Component 的形态

一个前端组件能力包建议采用下面的结构：

```text
release-risk-card/
  component.yaml
  props.schema.json
  actions.schema.json
  examples/
    medium-risk.json
  previews/
    medium-risk.png
```

`component.yaml` 记录组件的用途和使用要求：

```yaml
apiVersion: runtime.example/v1
kind: UIComponent

metadata:
  namespace: company
  name: release-risk-card
  version: 2.1.0
  description: Render a release risk assessment with evidence and actions.

spec:
  semanticRole: risk-assessment

  surfaces:
    - web
    - desktop

  propsSchema: props.schema.json
  actionSchema: actions.schema.json
  bundleDigest: sha256:1234567890abcdef

  capabilities:
    streaming: true
    interactive: true
    supportsPartialData: true
    supportsApproval: true

  requirements:
    minWidth: 480
    maxItems: 20
    supportedThemes:
      - light
      - dark
    accessibility:
      keyboardNavigation: true
      screenReaderLabels: true

  states:
    loading: builtin:spinner
    empty: builtin:empty-state
    error: builtin:error-card
    partial: builtin:progress

  fallback:
    component: builtin:markdown
```

`props.schema.json` 描述 Agent 可以传给组件的数据：

```json
{
  "type": "object",
  "required": ["riskLevel", "summary"],
  "properties": {
    "riskLevel": {
      "enum": ["low", "medium", "high"]
    },
    "summary": {
      "type": "string"
    },
    "evidence": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["text", "source"],
        "properties": {
          "text": { "type": "string" },
          "source": { "type": "string" }
        }
      }
    }
  },
  "additionalProperties": false
}
```

`actions.schema.json` 描述组件产生的用户动作：

```json
{
  "type": "object",
  "required": ["instanceId", "action"],
  "properties": {
    "instanceId": {
      "type": "string"
    },
    "action": {
      "enum": ["approve", "reject", "request_more_info"]
    },
    "comment": {
      "type": "string"
    }
  },
  "additionalProperties": false
}
```

组件 manifest 和 Schema 是后端保存的核心内容。编译后的 JavaScript、CSS 或其他渲染代码仍由前端 CDN 分发；如果 Runtime 同时承担前端插件分发，也可以把 bundle 存 MinIO，但 Agent Runtime 不应在运行期间加载它。

### Catalog 的连接与同步

前端在建立连接时注册当前界面可用的组件目录。第一次连接可以上传缺失的组件定义：

```json
{
  "type": "CUSTOM",
  "name": "ui.catalog.register",
  "value": {
    "appId": "llm-runtime-web",
    "surface": "web-desktop",
    "buildId": "2026.11.29.3",
    "catalogVersion": "catalog-v18",
    "catalogDigest": "sha256:abc123",
    "components": [
      {
        "id": "company.release-risk-card",
        "version": "2.1.0",
        "digest": "sha256:1234567890abcdef"
      },
      {
        "id": "builtin.markdown",
        "version": "1.0.0",
        "digest": "sha256:fedcba0987654321"
      }
    ]
  }
}
```

后端发现已有相同目录时，只返回目录快照引用：

```json
{
  "type": "CUSTOM",
  "name": "ui.catalog.ack",
  "value": {
    "snapshotId": "uicat_001",
    "reused": true
  }
}
```

后端缺少组件定义时，再要求前端上传缺失部分：

```json
{
  "type": "CUSTOM",
  "name": "ui.catalog.missing",
  "value": {
    "missing": [
      {
        "id": "company.release-risk-card",
        "version": "2.1.0",
        "digest": "sha256:1234567890abcdef"
      }
    ]
  }
}
```

后续连接再次携带相同的 `catalogDigest` 时，前端不需要重复上传组件的 Schema、示例和预览。推荐采用下面的同步流程：

1. 首次连接：登记完整目录，或只上传 Runtime 缺失的组件。
2. 后端保存不可变的组件版本和 Catalog Snapshot。
3. 后续连接：前端发送 `surface + buildId + catalogDigest`。
4. 目录未变化：复用已有快照。
5. 目录变化：只上传新增或变化组件的详细定义。
6. 新 Run 绑定解析后的 `surface_catalog_snapshot_id`。

Catalog 需要按 `tenant + appId + surface + clientBuild` 区分。不同 Web、桌面端和移动端构建版本可以拥有不同组件集合。

前端上传的组件描述属于数据，不是高优先级指令。生产环境应校验应用身份，最好要求 Catalog 由可信构建流程签名，或者只允许前端发送受信任部署中的目录引用。

### 组件的运行时使用

Agent 在构造上下文时先看到精简 Catalog，不直接加载所有详细 Schema：

```json
{
  "componentId": "company.release-risk-card",
  "version": "2.1.0",
  "purpose": "展示发布风险、证据和审批动作",
  "supports": ["streaming", "approval"]
}
```

当 Agent 真正使用组件时，Runtime 从 PostgreSQL 读取详细 Schema，校验数据并生成渲染事件：

```json
{
  "type": "CUSTOM",
  "name": "ui.render",
  "value": {
    "instanceId": "ui_inst_001",
    "componentId": "company.release-risk-card",
    "componentVersion": "2.1.0",
    "props": {
      "riskLevel": "medium",
      "summary": "综合判断为中风险",
      "evidence": []
    }
  }
}
```

用户操作组件后，前端返回带版本和实例关联的动作：

```json
{
  "type": "CUSTOM",
  "name": "ui.action",
  "value": {
    "instanceId": "ui_inst_001",
    "componentVersion": "2.1.0",
    "action": "approve",
    "comment": "同意按 5% 灰度发布"
  }
}
```

Runtime 需要校验该 `instanceId` 确实属于当前 Thread 和 Run，组件版本与创建实例时一致，并检查动作是否符合 `actions.schema.json`。通过后，再把动作转换为下一次 Agent Run 的输入。

如果当前前端不存在对应组件，或组件版本不兼容，Runtime 应使用 Catalog 中声明的 fallback，而不是在运行期间重新读取前端组件库。

### AG-UI 事件流

组件目录解决“前端能呈现什么”，AG-UI Event Stream 记录“运行期间实际发生了什么”。需要保存 Thread、Run、Message、Tool Call、State、Render Instance 和 Component Action。

第一版建议用 PostgreSQL 保存热数据：

```text
agui_threads
agui_events
agui_state_snapshots
agui_messages
ui_render_instances
ui_component_actions
```

现有运行表可以复用：

```text
sessions
runs
turns
tool_calls
```

建议的事件表：

```sql
CREATE TABLE agui_events (
    id                  uuid PRIMARY KEY,
    thread_id           text NOT NULL,
    run_id              text,
    stream_id           text NOT NULL,
    sequence_no         bigint NOT NULL,
    event_type          text NOT NULL,
    schema_version      text NOT NULL,
    direction           text NOT NULL,
    origin              text NOT NULL,
    catalog_snapshot_id text,
    payload             jsonb,
    payload_ref         text,
    idempotency_key     text,
    created_at          timestamptz NOT NULL,
    UNIQUE (stream_id, sequence_no),
    UNIQUE (stream_id, idempotency_key)
);
```

字段含义：

- `sequence_no`：运行时分配的单调序号，不能只依赖客户端时间。
- `event_type`：例如 `RUN_STARTED`、`TOOL_CALL_START`、`TOOL_CALL_RESULT`、`STATE_DELTA` 或 `CUSTOM`。
- `schema_version`：AG-UI Schema 版本，便于以后做兼容转换。
- `direction`：`agent_to_ui`、`ui_to_agent` 或 `internal`。
- `origin`：事件来源，例如 Runtime、Agent、Tool 或 Frontend。
- `catalog_snapshot_id`：本次交互使用的 Surface Catalog 快照。
- `payload`：普通大小的事件体。
- `payload_ref`：大内容放 MinIO 后的对象地址。
- `idempotency_key`：解决 SSE 重连或网络重试造成的事件重复。

事件示意：

```json
{
  "id": "evt_01J...",
  "threadId": "thread_123",
  "runId": "run_456",
  "sequence": 42,
  "timestamp": "2026-11-29T10:20:30Z",
  "type": "TOOL_CALL_START",
  "schemaVersion": "agui/v1",
  "catalogSnapshotId": "uicat_001",
  "payload": {
    "toolCallId": "call_789",
    "toolName": "github.search_issues",
    "arguments": {
      "query": "bug"
    }
  }
}
```

AG-UI 的 `STATE_SNAPSHOT`、`STATE_DELTA` 和消息事件需要做两层处理：

1. 原始事件完整追加到 `agui_events`，保证时间线和重放。
2. 同时维护当前可查询状态，例如 `agui_threads.current_state` 和 `agui_messages`，避免每次读取都重新播放全部事件。

大附件、大工具结果、完整消息快照和过大的组件 props 不能直接写入 `jsonb`，应存 MinIO：

```text
s3://run-artifacts/runs/run_456/events/evt_01J.../payload.json.zst
s3://ui-assets/catalogs/catalog-v18/release-risk-card/medium-risk.png
```

### AG-UI 应保存的记录

组件目录和事件流需要分别持久化：

```text
ui_component_versions
ui_catalog_snapshots
ui_catalog_components
thread_surface_bindings
ui_render_instances
ui_component_actions
agui_events
```

其中：

- `ui_component_versions` 保存组件 manifest、Props/Action Schema、示例、摘要、兼容范围和 bundle 哈希。
- `ui_catalog_snapshots` 保存某个应用构建版本实际可用的组件集合及其目录哈希。
- `ui_catalog_components` 关联 Catalog Snapshot 与具体组件版本。
- `thread_surface_bindings` 保存 AG-UI Thread 当前绑定的前端 surface 和 Catalog Snapshot。
- `ui_render_instances` 保存某次渲染使用的组件版本、实例 ID、props 哈希和持久化引用。
- `ui_component_actions` 保存用户动作、校验结果、接收时间和关联的 Agent 输入。
- `agui_events` 保存完整且有顺序的交互事件流。

保存详细组件契约不等于把所有组件文档都注入模型上下文。Runtime 应遵循渐进加载：

1. 默认只向 Agent 提供组件 ID、用途和能力摘要。
2. Agent 决定使用某个组件后，再加载对应 Schema。
3. 校验通过后生成 Render Instance 和 AG-UI 事件。
4. 用户动作回到 Runtime 后，再决定是否需要把完整组件说明放回上下文。

## 存储落点总结

| 数据 | 存储 |
|---|---|
| Skill/Tool/MCP manifest 和版本关系 | PostgreSQL |
| Skill/Tool 代码包、资产 | MinIO |
| MCP 配置版本 | PostgreSQL，原始 YAML 可作为版本对象归档 |
| MCP 工具/resource 发现快照 | PostgreSQL 元数据，大快照可放 MinIO |
| Agent、Tool Call、Run 状态 | PostgreSQL |
| UI Component manifest、Props/Action Schema 和目录快照 | PostgreSQL |
| 前端组件 bundle | 前端 CDN；自托管时可放 MinIO |
| UI 组件预览图和示例附件 | MinIO |
| Render Instance 和 Component Action | PostgreSQL |
| AG-UI 热事件流 | PostgreSQL |
| AG-UI 大 payload、附件 | MinIO |
| 当前 Thread 和状态投影 | PostgreSQL |
| 历史事件归档 | MinIO，后续可迁移 ClickHouse |
| 真实密钥 | Vault/KMS |

这样 Skill、Tool、MCP 都是可安装、可锁定、可回滚的能力包；前端组件目录通过连接时的增量同步保存为不可变 Catalog Snapshot，AG-UI 则记录组件渲染、用户操作以及每次 Run 可查询、可恢复、可回放的完整交互事实流。
