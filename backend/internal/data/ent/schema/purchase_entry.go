package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

// PurchaseEntry holds the schema definition for an individual purchase lot/record of an Entity.
type PurchaseEntry struct {
	ent.Schema
}

func (PurchaseEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
	}
}

func (PurchaseEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("entity_id"),
		index.Fields("purchase_date"),
	}
}

func (PurchaseEntry) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("entity_id", uuid.UUID{}),
		field.Float("quantity").
			Positive(),
		field.Float("unit_price").
			Default(0),
		field.Time("purchase_date").
			Optional().
			Nillable(),
		field.String("purchase_from").
			MaxLen(255).
			Optional(),
		field.String("notes").
			MaxLen(1000).
			Optional(),
	}
}

func (PurchaseEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("entity", Entity.Type).
			Field("entity_id").
			Ref("purchase_entries").
			Required().
			Unique(),
	}
}
