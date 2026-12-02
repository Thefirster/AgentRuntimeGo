package schema

import (
	"encoding/json"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// StorageObject 对应 storage_objects 表。
type StorageObject struct {
	ent.Schema
}

func (StorageObject) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.Enum("object_kind").
			Values("capability_package", "agui_component").
			Immutable(),
		field.Enum("backend").
			Values("minio").
			Default("minio").
			Immutable(),
		field.String("bucket").
			MaxLen(255).
			Immutable(),
		field.String("object_key").
			MaxLen(1024).
			Immutable(),
		field.String("storage_version_id").
			MaxLen(1024).
			Optional().
			Nillable(),
		field.String("sha256").
			MaxLen(64).
			Immutable(),
		field.Int64("size_bytes").
			NonNegative().
			Immutable(),
		field.String("content_type").
			MaxLen(255).
			Default("application/octet-stream").
			Immutable(),
		field.String("etag").
			MaxLen(1024).
			Optional().
			Nillable(),
		field.JSON("object_metadata_json", json.RawMessage{}).
			Default(json.RawMessage("{}")).
			Immutable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

func (StorageObject) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("capability_versions", CapabilityVersion.Type),
		edge.To("agui_components", AGUIComponent.Type),
	}
}

func (StorageObject) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("backend", "bucket", "object_key").
			Unique().
			StorageKey("uq_storage_objects_location"),
		index.Fields("tenant_id", "object_kind", "created_at").
			StorageKey("idx_storage_objects_tenant_kind"),
	}
}

func (StorageObject) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entsql.Annotation{Table: "storage_objects"},
	}
}
