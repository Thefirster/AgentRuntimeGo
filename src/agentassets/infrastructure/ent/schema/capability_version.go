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

// CapabilityVersion 对应 capability_versions 表。
type CapabilityVersion struct {
	ent.Schema
}

func (CapabilityVersion) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.UUID("capability_id", uuid.UUID{}).
			Immutable(),
		field.String("version").
			MaxLen(128).
			Immutable(),
		field.Enum("status").
			Values("draft", "validated", "published", "revoked").
			Default("draft"),
		field.UUID("storage_object_id", uuid.UUID{}).
			Immutable(),
		field.String("entry_path").
			MaxLen(1024).
			Immutable(),
		field.String("schema_version").
			MaxLen(64).
			Default("v1").
			Immutable(),
		field.JSON("manifest_summary_json", json.RawMessage{}).
			Default(json.RawMessage("{}")).
			Immutable(),
		field.String("manifest_sha256").
			MaxLen(64).
			Immutable(),
		field.Text("source_uri").
			Optional().
			Nillable(),
		field.Time("validated_at").
			Optional().
			Nillable(),
		field.Time("published_at").
			Optional().
			Nillable(),
		field.Time("revoked_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

func (CapabilityVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("capability", CapabilityPackage.Type).
			Ref("versions").
			Field("capability_id").
			Unique().
			Required().
			Immutable(),
		edge.From("storage_object", StorageObject.Type).
			Ref("capability_versions").
			Field("storage_object_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (CapabilityVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "capability_id", "version").
			Unique().
			StorageKey("uq_capability_versions_number"),
		index.Fields("tenant_id", "capability_id", "status", "created_at").
			StorageKey("idx_capability_versions_lookup"),
	}
}

func (CapabilityVersion) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entsql.Annotation{Table: "capability_versions"},
	}
}
