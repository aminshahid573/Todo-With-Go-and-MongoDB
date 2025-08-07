package types

import (
	"time"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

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

// user handler req/res
type ChangeNameRequest struct {
	NewName string `json:"new_name" validate:"required,min=3,max=50"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required,min=8"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// todo handler req/res
type CreateTodoRequest struct {
	Title    string     `json:"title" validate:"required,min=3,max=200"`
	Content  string     `json:"content,omitempty" validate:"max=1000"`
	Priority string     `json:"priority,omitempty" validate:"omitempty,oneof=low medium high"`
	DueDate  *time.Time `json:"due_date,omitempty"`
	Tags     []string   `json:"tags,omitempty" validate:"dive,required"`
}

type TodoFilter struct {
	UserId    bson.ObjectID `json:"-"`
	Completed *bool
	Priority  string
	Tag       string
	Search    string
	SortBy    string
	SortOrder string
	Page      int
	Limit     int
}

type TodoPaginatedResponse struct {
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
	Total      int64              `json:"total"`
	TotalPages int                `json:"total_pages"`
	HasNext    bool               `json:"has_next"`
	HasPrev    bool               `json:"has_prev"`
	NextPage   *int               `json:"next_page,omitempty"`
	PrevPage   *int               `json:"prev_page,omitempty"`
	Timestamp  time.Time          `json:"timestamp"`
	Todos      []models.TodoModel `json:"todos"`
}

type GetTodosAggregatedResult struct {
	Data       []models.TodoModel `json:"data"`
	TotalCount int32              `json:"totalCount"`
}

type FacetRawResult struct {
	Data       []models.TodoModel `bson:"data"`
	TotalCount []struct {
		Total int32 `bson:"total"`
	} `bson:"totalCount"`
}
