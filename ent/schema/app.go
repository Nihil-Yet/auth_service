package schema

import (
	"time"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type App struct {
	ent.Schema
}

// Определение полей
func (App) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.String("secret_hash").
			Sensitive().
			Annotations(entgql.Skip()).
			NotEmpty(),
		field.String("domain").
			NotEmpty().
			Annotations(entgql.OrderField("DOMAIN")),
		field.Text("data"),
		field.UUID("user_id", uuid.UUID{}),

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
func (App) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("apps").      // Ребро user из App на ребро apps из User
			Unique().         // Один User для App Many2One
			Field("user_id"). // Хранить FK в существующем поле user_id
			Required(),       // User обязателен для существования App

		edge.To("tokens", Token.Type), // У одного App много Tokens
	}
}
