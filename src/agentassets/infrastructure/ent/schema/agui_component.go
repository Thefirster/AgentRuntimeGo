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

// AGUIComponent 对应 agui_components 表。
type AGUIComponent struct {
	ent.Schema
}

func (AGUIComponent) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.String("component_key").
			MaxLen(192),
		field.String("name").
			MaxLen(128),
		field.String("display_name").
			MaxLen(256).
			Optional().
			Nillable(),
		field.String("version").
			MaxLen(128),
		field.String("surface").
			MaxLen(128),
		field.Enum("status").
			Values("draft", "published", "disabled").
			Default("draft"),
		field.UUID("storage_object_id", uuid.UUID{}),
		field.JSON("summary_json", json.RawMessage{}).
			Default(json.RawMessage("{}")),
		field.String("manifest_sha256").
			MaxLen(64),
		field.String("bundle_digest").
			MaxLen(64).
			Optional().
			Nillable(),
		field.Bool("enabled").
			Default(true),
		field.Time("published_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (AGUIComponent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("storage_object", StorageObject.Type).
			Ref("agui_components").
			Field("storage_object_id").
			Unique().
			Required(),
	}
}

func (AGUIComponent) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "component_key", "version", "surface").
			Unique().
			StorageKey("uq_agui_components_identity"),
		index.Fields("tenant_id", "surface", "component_key", "status", "enabled").
			StorageKey("idx_agui_components_lookup"),
	}
}

func (AGUIComponent) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entsql.Annotation{Table: "agui_components"},
	}
}
