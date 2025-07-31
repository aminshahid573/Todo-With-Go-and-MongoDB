package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type TodoModel struct {
	BaseModel `bson:",inline"`
	UserId    bson.ObjectID `bson:"user_id" json:"user_id"`
	Title     string        `bson:"title" json:"title" validate:"required,min=3,mx=200"`
	Content   string        `bson:"content" json:"content" validate:"max=1000"`
	Completed bool          `bson:"completed" json:"completed"`
	Priority  string        `bson:"priority" json:"priority" validate:"oneof=low medium high"`
	DueDate   *time.Time    `bson:"due_date,omitempty" json:"due_date,omitempty" validate:""`
	Tags      []string      `bson:"tags" json:"tags" validate:""`
}
