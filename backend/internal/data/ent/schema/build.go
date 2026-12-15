package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

// Build holds the schema definition for the Build entity.
type Build struct {
	ent.Schema
}

func (Build) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		GroupMixin{ref: "builds", field: "group_id"},
	}
}

func (Build) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name"),
		index.Fields("status"),
		index.Fields("group_id"),
	}
}

// Fields of the Build.
func (Build) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(2500).
			Optional(),
		field.Enum("status").
			Values("draft", "built", "disassembled").
			Default("draft"),
		field.Bool("stock_consumed").
			Default(false),
		field.Time("consumed_at").
			Optional().
			Nillable(),
		field.String("image_path").
			MaxLen(512).
			Optional().
			Nillable(),
		field.String("image_mime").
			MaxLen(128).
			Optional().
			Nillable(),
	}
}

// Edges of the Build.
func (Build) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("build_items", BuildItem.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}),
	}
}
