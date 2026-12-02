package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// CapabilityPackage 对应 capability_packages 表。
type CapabilityPackage struct {
	ent.Schema
}

func (CapabilityPackage) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.Enum("kind").
			Values("skill", "tool", "mcp"),
		field.String("namespace").
			MaxLen(128),
		field.String("name").
			MaxLen(128),
		field.String("display_name").
			MaxLen(256).
			Optional().
			Nillable(),
		field.Text("description").
			Default(""),
		field.UUID("active_version_id", uuid.UUID{}).
			Optional().
			Nillable(),
		field.Bool("enabled").
			Default(true),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (CapabilityPackage) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("versions", CapabilityVersion.Type),
	}
}

func (CapabilityPackage) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "kind", "namespace", "name").
			Unique().
			StorageKey("uq_capability_packages_identity"),
	}
}

func (CapabilityPackage) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entsql.Annotation{Table: "capability_packages"},
	}
}
