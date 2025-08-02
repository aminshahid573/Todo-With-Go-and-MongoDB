package types

import "time"

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=3,max=50"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginResponse struct {
	User         *UserResponse `json:"user"`
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"-"`
}

type UserResponse struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	IsActive    bool       `json:"is_active"`
	Role        string     `json:"role"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"-"`
}

//user handler req/res
type ChangeNameRequest struct {
	NewName string `json:"new_name" validate:"required,min=3,max=50"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required,min=8"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

//todo handler req/res
type CreateTodoRequest struct {
	Title    string    `json:"title" validate:"required,min=3,max=200"`
	Content  string    `json:"content,omitempty" validate:"max=1000"`
	Priority string    `json:"priority,omitempty" validate:"omitempty,oneof=low medium high"`
	DueDate  time.Time `json:"due_date,omitempty"`
	Tags     []string  `json:"tags,omitempty" validate:"dive,required"`
}
