package models

import "time"

type UserModel struct {
	BaseModel   `bson:",inline"`
	Email       string     `bson:"email" json:"email" validate:"required"`
	Password    string     `bson:"password" json:"-" validate:"required"`
	Name        string     `bson:"name" json:"name" validate:"required"`
	IsActive    bool       `bson:"is_active" json:"is_active"`
	Role        string     `bson:"role" json:"role"`
	LastLoginAt *time.Time `bson:"last_login_at,omitempty" json:"last_login_at,omitempty" `
}

func (u *UserModel) GetId() string {
	return u.ID.Hex()
}

func (u *UserModel) CollectionName() string {
	return "users"
}
