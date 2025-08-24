package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Greeting holds the schema definition for the Greeting entity.
type Greeting struct {
	ent.Schema
}

// Fields of the Greeting.
func (Greeting) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique(),
		field.String("message").NotEmpty(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the Greeting.
func (Greeting) Edges() []ent.Edge {
	return nil
}
