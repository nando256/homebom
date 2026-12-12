package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

// BuildItem holds the schema definition for the BuildItem entity.
type BuildItem struct {
	ent.Schema
}

func (BuildItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
	}
}

func (BuildItem) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("build_id", "entity_id").Unique(),
		index.Fields("entity_id"),
	}
}

// Fields of the BuildItem.
func (BuildItem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("build_id", uuid.UUID{}),
		field.UUID("entity_id", uuid.UUID{}),
		field.Int("quantity").
			Positive(),
		field.String("notes").
			MaxLen(1000).
			Optional(),
	}
}

// Edges of the BuildItem.
func (BuildItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("build", Build.Type).
			Field("build_id").
			Ref("build_items").
			Required().
			Unique(),
		edge.From("entity", Entity.Type).
			Field("entity_id").
			Ref("build_items").
			Required().
			Unique(),
	}
}
