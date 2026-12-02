-- LLM Runtime capability and AG-UI storage schema.
-- PostgreSQL 13+ is required.
--
-- Storage split:
--   PostgreSQL: version metadata, queryable projections, relationships, object references
--   MinIO: immutable package contents and detailed component files

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE SCHEMA IF NOT EXISTS llm_runtime;

SET LOCAL search_path TO llm_runtime, public;

-- ---------------------------------------------------------------------------
-- Logical capabilities: one row per Skill, Tool, or MCP server.
-- ---------------------------------------------------------------------------
CREATE TABLE llm_runtime.capability_packages (
    id                uuid        NOT NULL DEFAULT gen_random_uuid(),
    tenant_id         uuid        NOT NULL,
    kind              text        NOT NULL,
    namespace         text        NOT NULL,
    name              text        NOT NULL,
    display_name      text,
    description       text        NOT NULL DEFAULT '',
    active_version_id uuid,
    enabled           boolean     NOT NULL DEFAULT true,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT pk_capability_packages
        PRIMARY KEY (id),
    CONSTRAINT uq_capability_packages_identity
        UNIQUE (tenant_id, kind, namespace, name),
    CONSTRAINT uq_capability_packages_tenant_id
        UNIQUE (tenant_id, id),
    CONSTRAINT ck_capability_packages_kind
        CHECK (kind IN ('skill', 'tool', 'mcp')),
    CONSTRAINT ck_capability_packages_namespace
        CHECK (char_length(btrim(namespace)) BETWEEN 1 AND 128),
    CONSTRAINT ck_capability_packages_name
        CHECK (char_length(btrim(name)) BETWEEN 1 AND 128),
    CONSTRAINT ck_capability_packages_display_name
        CHECK (display_name IS NULL OR char_length(btrim(display_name)) BETWEEN 1 AND 256)
);

COMMENT ON TABLE llm_runtime.capability_packages IS
    'Skill、Tool、MCP 的逻辑身份表；具体内容由不可变版本和 MinIO 对象承载。';
COMMENT ON COLUMN llm_runtime.capability_packages.tenant_id IS
    '租户 ID，当前保留用于后续权限、配额和行级隔离。';
COMMENT ON COLUMN llm_runtime.capability_packages.kind IS
    '能力类型：skill、tool 或 mcp。';
COMMENT ON COLUMN llm_runtime.capability_packages.namespace IS
    '能力命名空间，例如 company 或 builtin。';
COMMENT ON COLUMN llm_runtime.capability_packages.name IS
    '能力稳定名称，例如 pdf-report。';
COMMENT ON COLUMN llm_runtime.capability_packages.display_name IS
    '面向用户的显示名称。';
COMMENT ON COLUMN llm_runtime.capability_packages.description IS
    '精简用途描述，用于列表展示和 Agent 能力发现。';
COMMENT ON COLUMN llm_runtime.capability_packages.active_version_id IS
    '当前使用版本；必须属于同一租户和同一能力，允许为空。';
COMMENT ON COLUMN llm_runtime.capability_packages.enabled IS
    '是否允许新的 Run 使用该能力；历史 Run 仍可引用既有版本。';

-- ---------------------------------------------------------------------------
-- Generic object metadata. This is a PostgreSQL table that indexes MinIO
-- objects; it is not a database inside MinIO.
-- ---------------------------------------------------------------------------
CREATE TABLE llm_runtime.storage_objects (
    id                 uuid        NOT NULL DEFAULT gen_random_uuid(),
    tenant_id          uuid        NOT NULL,
    object_kind        text        NOT NULL,
    backend            text        NOT NULL DEFAULT 'minio',
    bucket             text        NOT NULL,
    object_key         text        NOT NULL,
    storage_version_id text,
    sha256             text        NOT NULL,
    size_bytes         bigint      NOT NULL,
    content_type       text        NOT NULL DEFAULT 'application/octet-stream',
    etag               text,
    object_metadata_json jsonb     NOT NULL DEFAULT '{}'::jsonb,
    created_at         timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT pk_storage_objects
        PRIMARY KEY (id),
    CONSTRAINT uq_storage_objects_location
        UNIQUE (backend, bucket, object_key),
    CONSTRAINT uq_storage_objects_tenant_id
        UNIQUE (tenant_id, id),
    CONSTRAINT ck_storage_objects_kind
        CHECK (object_kind IN (
            'capability_package',
            'agui_component'
        )),
    CONSTRAINT ck_storage_objects_backend
        CHECK (backend = 'minio'),
    CONSTRAINT ck_storage_objects_bucket
        CHECK (char_length(btrim(bucket)) BETWEEN 1 AND 255),
    CONSTRAINT ck_storage_objects_key
        CHECK (
            char_length(object_key) BETWEEN 1 AND 1024
            AND left(object_key, 1) <> '/'
            AND object_key !~ '(^|/)\.\.(/|$)'
        ),
    CONSTRAINT ck_storage_objects_sha256
        CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT ck_storage_objects_size
        CHECK (size_bytes >= 0)
);

COMMENT ON TABLE llm_runtime.storage_objects IS
    'MinIO 对象元数据；能力包和 AG-UI 组件共用这张表。';
COMMENT ON COLUMN llm_runtime.storage_objects.tenant_id IS
    '对象所属租户，和引用它的业务记录保持一致。';
COMMENT ON COLUMN llm_runtime.storage_objects.object_kind IS
    '对象类型：能力包或 AG-UI 组件。';
COMMENT ON COLUMN llm_runtime.storage_objects.backend IS
    '对象存储后端，当前版本仅支持 minio。';
COMMENT ON COLUMN llm_runtime.storage_objects.bucket IS
    'MinIO bucket 名称。';
COMMENT ON COLUMN llm_runtime.storage_objects.object_key IS
    'MinIO 对象 Key；只存稳定地址，不存会过期的预签名 URL。';
COMMENT ON COLUMN llm_runtime.storage_objects.storage_version_id IS
    'MinIO 对象版本 ID，启用版本控制后可由对象存储返回。';
COMMENT ON COLUMN llm_runtime.storage_objects.sha256 IS
    '完整对象内容的 64 位小写十六进制 SHA-256。';
COMMENT ON COLUMN llm_runtime.storage_objects.size_bytes IS
    '对象大小，单位字节。';
COMMENT ON COLUMN llm_runtime.storage_objects.etag IS
    'MinIO 返回的 ETag，仅用于诊断和一致性辅助校验。';
COMMENT ON COLUMN llm_runtime.storage_objects.object_metadata_json IS
    '压缩格式、包内文件索引、加密参数等辅助元数据。';

-- ---------------------------------------------------------------------------
-- Immutable capability versions. The full package remains in MinIO.
-- ---------------------------------------------------------------------------
CREATE TABLE llm_runtime.capability_versions (
    id                    uuid        NOT NULL DEFAULT gen_random_uuid(),
    tenant_id             uuid        NOT NULL,
    capability_id         uuid        NOT NULL,
    version               text        NOT NULL,
    status                text        NOT NULL DEFAULT 'draft',
    storage_object_id     uuid        NOT NULL,
    entry_path            text        NOT NULL,
    schema_version        text        NOT NULL DEFAULT 'v1',
    manifest_summary_json jsonb       NOT NULL DEFAULT '{}'::jsonb,
    manifest_sha256       text        NOT NULL,
    source_uri            text,
    validated_at          timestamptz,
    published_at          timestamptz,
    revoked_at            timestamptz,
    created_at            timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT pk_capability_versions
        PRIMARY KEY (id),
    CONSTRAINT uq_capability_versions_number
        UNIQUE (tenant_id, capability_id, version),
    CONSTRAINT uq_capability_versions_tenant_id
        UNIQUE (tenant_id, id),
    CONSTRAINT uq_capability_versions_owner
        UNIQUE (tenant_id, id, capability_id),
    CONSTRAINT fk_capability_versions_package
        FOREIGN KEY (tenant_id, capability_id)
        REFERENCES llm_runtime.capability_packages (tenant_id, id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT,
    CONSTRAINT fk_capability_versions_storage
        FOREIGN KEY (tenant_id, storage_object_id)
        REFERENCES llm_runtime.storage_objects (tenant_id, id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT,
    CONSTRAINT ck_capability_versions_number
        CHECK (version ~ '^[0-9A-Za-z][0-9A-Za-z.+_-]{0,127}$'),
    CONSTRAINT ck_capability_versions_status
        CHECK (status IN ('draft', 'validated', 'published', 'revoked')),
    CONSTRAINT ck_capability_versions_entry_path
        CHECK (
            char_length(entry_path) BETWEEN 1 AND 1024
            AND left(entry_path, 1) <> '/'
            AND entry_path !~ '(^|/)\.\.(/|$)'
        ),
    CONSTRAINT ck_capability_versions_manifest_sha256
        CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$')
);

COMMENT ON TABLE llm_runtime.capability_versions IS
    'Skill、Tool、MCP 的不可变版本索引；完整包正文和资产存放在 MinIO。';
COMMENT ON COLUMN llm_runtime.capability_versions.capability_id IS
    '所属逻辑能力，对应 capability_packages.id。';
COMMENT ON COLUMN llm_runtime.capability_versions.version IS
    '同一能力内唯一的不可变版本号。';
COMMENT ON COLUMN llm_runtime.capability_versions.status IS
    '版本状态：draft、validated、published 或 revoked。';
COMMENT ON COLUMN llm_runtime.capability_versions.storage_object_id IS
    '完整能力包对应的 MinIO 对象。';
COMMENT ON COLUMN llm_runtime.capability_versions.entry_path IS
    '包内入口文件路径，例如 SKILL.md、tool.yaml 或 mcp.yaml。';
COMMENT ON COLUMN llm_runtime.capability_versions.schema_version IS
    'manifest Schema 版本，用于后续兼容迁移。';
COMMENT ON COLUMN llm_runtime.capability_versions.manifest_summary_json IS
    '从 manifest 解析出的可查询摘要，不保存 SKILL.md 等完整正文。';
COMMENT ON COLUMN llm_runtime.capability_versions.manifest_sha256 IS
    'manifest 文件哈希，用于校验 PostgreSQL 摘要和 MinIO 包内容一致。';
COMMENT ON COLUMN llm_runtime.capability_versions.source_uri IS
    '可选来源地址，例如 Git 仓库 URL 和提交标识。';

-- A composite foreign key ensures that active_version_id belongs to the
-- package itself and not merely to another package in the same tenant.
ALTER TABLE llm_runtime.capability_packages
    ADD CONSTRAINT fk_capability_packages_active_version
    FOREIGN KEY (tenant_id, active_version_id, id)
    REFERENCES llm_runtime.capability_versions (tenant_id, id, capability_id)
    ON UPDATE RESTRICT
    ON DELETE RESTRICT;

-- ---------------------------------------------------------------------------
-- AG-UI component versions. Full component definitions are in MinIO.
-- ---------------------------------------------------------------------------
CREATE TABLE llm_runtime.agui_components (
    id                 uuid        NOT NULL DEFAULT gen_random_uuid(),
    tenant_id          uuid        NOT NULL,
    component_key      text        NOT NULL,
    name               text        NOT NULL,
    display_name       text,
    version            text        NOT NULL,
    surface            text        NOT NULL,
    status             text        NOT NULL DEFAULT 'draft',
    storage_object_id  uuid        NOT NULL,
    summary_json       jsonb       NOT NULL DEFAULT '{}'::jsonb,
    manifest_sha256    text        NOT NULL,
    bundle_digest      text,
    enabled            boolean     NOT NULL DEFAULT true,
    published_at       timestamptz,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT pk_agui_components
        PRIMARY KEY (id),
    CONSTRAINT uq_agui_components_identity
        UNIQUE (tenant_id, component_key, version, surface),
    CONSTRAINT fk_agui_components_storage
        FOREIGN KEY (tenant_id, storage_object_id)
        REFERENCES llm_runtime.storage_objects (tenant_id, id)
        ON UPDATE RESTRICT
        ON DELETE RESTRICT,
    CONSTRAINT ck_agui_components_key
        CHECK (component_key ~ '^[0-9A-Za-z][0-9A-Za-z._-]{0,191}$'),
    CONSTRAINT ck_agui_components_name
        CHECK (char_length(btrim(name)) BETWEEN 1 AND 128),
    CONSTRAINT ck_agui_components_display_name
        CHECK (display_name IS NULL OR char_length(btrim(display_name)) BETWEEN 1 AND 256),
    CONSTRAINT ck_agui_components_version
        CHECK (version ~ '^[0-9A-Za-z][0-9A-Za-z.+_-]{0,127}$'),
    CONSTRAINT ck_agui_components_surface
        CHECK (char_length(btrim(surface)) BETWEEN 1 AND 128),
    CONSTRAINT ck_agui_components_status
        CHECK (status IN ('draft', 'published', 'disabled')),
    CONSTRAINT ck_agui_components_manifest_sha256
        CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT ck_agui_components_bundle_digest
        CHECK (bundle_digest IS NULL OR bundle_digest ~ '^[0-9a-f]{64}$')
);

COMMENT ON TABLE llm_runtime.agui_components IS
    'AG-UI 前端组件版本索引；完整组件定义、Schema 和示例存放在 MinIO。';
COMMENT ON COLUMN llm_runtime.agui_components.tenant_id IS
    '组件所属租户，当前保留用于后续权限和资源隔离。';
COMMENT ON COLUMN llm_runtime.agui_components.component_key IS
    '组件稳定标识，例如 company.release-risk-card。';
COMMENT ON COLUMN llm_runtime.agui_components.version IS
    '组件版本号。';
COMMENT ON COLUMN llm_runtime.agui_components.surface IS
    '组件适用的前端界面，例如 web、desktop 或 mobile。';
COMMENT ON COLUMN llm_runtime.agui_components.status IS
    '组件状态：draft、published 或 disabled。';
COMMENT ON COLUMN llm_runtime.agui_components.storage_object_id IS
    '完整 component.yaml、Props/Action Schema 和示例的 MinIO 对象。';
COMMENT ON COLUMN llm_runtime.agui_components.summary_json IS
    '组件用途、能力和降级信息摘要，供 Agent 快速发现，不包含完整 Schema。';
COMMENT ON COLUMN llm_runtime.agui_components.manifest_sha256 IS
    '完整组件 manifest 的哈希。';
COMMENT ON COLUMN llm_runtime.agui_components.bundle_digest IS
    '前端构建产物哈希，用于确认前后端登记的组件实现版本一致。';
COMMENT ON COLUMN llm_runtime.agui_components.enabled IS
    '当前是否允许 Runtime 在 Catalog 中使用该组件版本。';

-- ---------------------------------------------------------------------------
-- Common indexes.
-- ---------------------------------------------------------------------------
CREATE INDEX idx_capability_packages_lookup
    ON llm_runtime.capability_packages (tenant_id, kind, enabled);

CREATE INDEX idx_capability_versions_lookup
    ON llm_runtime.capability_versions
    (tenant_id, capability_id, status, created_at DESC);

CREATE INDEX idx_capability_versions_manifest_summary_json
    ON llm_runtime.capability_versions
    USING gin (manifest_summary_json jsonb_path_ops);

CREATE INDEX idx_storage_objects_tenant_kind
    ON llm_runtime.storage_objects (tenant_id, object_kind, created_at DESC);

CREATE INDEX idx_agui_components_lookup
    ON llm_runtime.agui_components
    (tenant_id, surface, component_key, status, enabled);

CREATE INDEX idx_agui_components_summary
    ON llm_runtime.agui_components
    USING gin (summary_json jsonb_path_ops);

-- ---------------------------------------------------------------------------
-- Update and immutability guards.
-- ---------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION llm_runtime.set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at := clock_timestamp();
    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION llm_runtime.set_updated_at() IS
    '在更新可变记录时自动维护 updated_at。';

CREATE TRIGGER trg_capability_packages_updated_at
BEFORE UPDATE ON llm_runtime.capability_packages
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.set_updated_at();

CREATE TRIGGER trg_agui_components_updated_at
BEFORE UPDATE ON llm_runtime.agui_components
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.set_updated_at();

CREATE OR REPLACE FUNCTION llm_runtime.enforce_capability_version_immutable()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.capability_id IS DISTINCT FROM OLD.capability_id
       OR NEW.version IS DISTINCT FROM OLD.version
       OR NEW.storage_object_id IS DISTINCT FROM OLD.storage_object_id
       OR NEW.entry_path IS DISTINCT FROM OLD.entry_path
       OR NEW.schema_version IS DISTINCT FROM OLD.schema_version
       OR NEW.manifest_summary_json IS DISTINCT FROM OLD.manifest_summary_json
       OR NEW.manifest_sha256 IS DISTINCT FROM OLD.manifest_sha256
       OR NEW.source_uri IS DISTINCT FROM OLD.source_uri
       OR NEW.created_at IS DISTINCT FROM OLD.created_at
    THEN
        RAISE EXCEPTION USING
            MESSAGE = format(
                'capability version %s is immutable; create a new version instead',
                OLD.id
            ),
            HINT = 'Only status, validation, publication, and revocation timestamps may change.',
            ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION llm_runtime.enforce_capability_version_immutable() IS
    '禁止原地修改能力版本的内容标识，只允许状态和生命周期时间变化。';

CREATE TRIGGER trg_capability_versions_immutable
BEFORE UPDATE ON llm_runtime.capability_versions
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.enforce_capability_version_immutable();

CREATE OR REPLACE FUNCTION llm_runtime.require_storage_object_kind()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    expected_kind text := TG_ARGV[0];
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM llm_runtime.storage_objects AS storage
        WHERE storage.id = NEW.storage_object_id
          AND storage.tenant_id = NEW.tenant_id
          AND storage.object_kind = expected_kind
    ) THEN
        RAISE EXCEPTION USING
            MESSAGE = format(
                'storage object %s must have kind %L for table %I',
                NEW.storage_object_id,
                expected_kind,
                TG_TABLE_NAME
            ),
            ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$;

COMMENT ON FUNCTION llm_runtime.require_storage_object_kind() IS
    '确保能力版本和 AG-UI 组件只能引用各自类型的 MinIO 对象。';

CREATE TRIGGER trg_capability_versions_storage_kind
BEFORE INSERT OR UPDATE OF tenant_id, storage_object_id
ON llm_runtime.capability_versions
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.require_storage_object_kind('capability_package');

CREATE TRIGGER trg_agui_components_storage_kind
BEFORE INSERT OR UPDATE OF tenant_id, storage_object_id
ON llm_runtime.agui_components
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.require_storage_object_kind('agui_component');

CREATE OR REPLACE FUNCTION llm_runtime.reject_storage_object_update()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION USING
        MESSAGE = format('storage object %s is immutable', OLD.id),
        HINT = 'Upload a new object and insert a new metadata row instead.',
        ERRCODE = '23514';
END;
$$;

COMMENT ON FUNCTION llm_runtime.reject_storage_object_update() IS
    'MinIO 对象记录不可原地修改，新内容必须生成新对象。';

CREATE TRIGGER trg_storage_objects_immutable
BEFORE UPDATE ON llm_runtime.storage_objects
FOR EACH ROW
EXECUTE FUNCTION llm_runtime.reject_storage_object_update();

COMMIT;
