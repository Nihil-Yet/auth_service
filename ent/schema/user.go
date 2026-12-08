package schema

import (
	"time"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

// Определение полей
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		field.String("name").
			NotEmpty().
			Annotations(entgql.OrderField("NAME")),
		field.String("email").
			NotEmpty().Unique().
			Annotations(entgql.OrderField("EMAIL")),
		field.String("password_hash").
			Sensitive().
			Annotations(entgql.Skip()).
			NotEmpty(),

		field.Enum("role").
			Values(
				"ADMIN",
				"BUYER",
				"SUPPORT",
			).Default("BUYER").
			Annotations(entgql.OrderField("ROLE")),

		field.Int("team_id").Optional().Nillable(),
		field.Int("file_id").Optional().Nillable(),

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
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("apps", App.Type), // У одного User много App
	}
}
