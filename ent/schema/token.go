package schema

import (
	"time"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Token struct {
	ent.Schema
}

// Определение полей
func (Token) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.UUID("app_id", uuid.UUID{}),

		field.String("code").
			Optional().
			Nillable(),
		field.String("access").
			Optional().
			Nillable(),
		field.String("refresh").
			Optional().
			Nillable(),

		field.Text("data"),
		field.Int64("expired_at"),

		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Annotations(entgql.OrderField("CREATED_AT")),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Annotations(entgql.OrderField("UPDATED_AT")),
		field.Time("archived_at").
			Optional().
			Nillable().
			Annotations(entgql.OrderField("ARCHIVED_AT")),
	}
}

// Определение связей
func (Token) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("app", App.Type).
			Ref("tokens").   // Ребро app из Token на ребро tokens из App
			Unique().        // Один App для Token Many2One
			Field("app_id"). // Хранить FK в существующем поле app_id
			Required(),      // App обязателен для существования Token
	}
}
