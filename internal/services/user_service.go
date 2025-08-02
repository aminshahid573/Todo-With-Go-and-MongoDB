package services

import (
	"context"
	"fmt"

	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserService struct {
	userRepo  repositories.UserRepository
	tokenRepo repositories.TokenRepository
}

func NewUserService(userRepo repositories.UserRepository, tokenRepo repositories.TokenRepository) *UserService {
	return &UserService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

// SessionDetails is a DTO (Data Transfer Object) for the response.
type SessionDetails struct {
	DeviceID  string `json:"deviceId"`
	IPAddress string `json:"ipAddress"`
	UserAgent string `json:"userAgent"`
	LastSeen  string `json:"lastSeen"`
}

func (us *UserService) GetCurrentUser(ctx context.Context) (*models.UserModel, error) {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return nil, fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("inavlid userid")
	}

	user, err := us.userRepo.FindByID(ctx, oid)

	return user, err
}

func (us *UserService) ChangeName(ctx context.Context, req *types.ChangeNameRequest) error {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return fmt.Errorf("inavlid userid")
	}

	update := bson.M{"$set": bson.M{"name": req.NewName}}

	err = us.userRepo.UpdateByID(ctx, oid, update)
	if err != nil {
		return fmt.Errorf("failed to change name")
	}

	return nil
}

func (us *UserService) ChangePassword(ctx context.Context, req *types.ChangePasswordRequest) error {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return fmt.Errorf("inavlid userid")
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return fmt.Errorf("inavlid userid")
	}

	user, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return nil
	}

	if err = utils.CheckHashedPassword(user.Password, req.OldPassword); err != nil {
		return fmt.Errorf("incorrect old password")
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password")
	}

	update := bson.M{"$set": bson.M{"password": hashedPassword}}

	if err = us.userRepo.UpdateByID(ctx, user.ID, update); err != nil {
		return err
	}

	return nil
}

func (us *UserService) GetUserById(ctx context.Context, userId string) (*models.UserModel, error) {
	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("inavlid userid")
	}

	user, err := us.userRepo.FindByID(ctx, oid)
	return user, err
}

func (us *UserService) ActivateUser(ctx context.Context, id string) error {

	//chech role
	currentUserId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return fmt.Errorf("inavlid userid of logded in user")
	}

	oid, err := bson.ObjectIDFromHex(currentUserId)
	if err != nil {
		return fmt.Errorf("inavlid userid of logded in user")
	}

	currentUser, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return nil
	}

	if currentUser.Role != "admin" {
		return fmt.Errorf("operation not allowed : Required role admin")
	}

	oid, err = bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("inavlid userid")
	}

	update := bson.M{"$set": bson.M{"is_active": true}}

	err = us.userRepo.UpdateByID(ctx, oid, update)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fmt.Errorf("no user with the given userID")
		}
		return err
	}

	return nil
}

func (us *UserService) DeactivateUser(ctx context.Context, id string) error {

	//chech role
	currentUserId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return fmt.Errorf("inavlid userid of logded in user")
	}

	oid, err := bson.ObjectIDFromHex(currentUserId)
	if err != nil {
		return fmt.Errorf("inavlid userid of logded in user")
	}

	currentUser, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return nil
	}

	if currentUser.Role != "admin" {
		return fmt.Errorf("operation not allowed : Required role admin")
	}

	oid, err = bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("inavlid userid")
	}

	update := bson.M{"$set": bson.M{"is_active": false}}

	err = us.userRepo.UpdateByID(ctx, oid, update)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return fmt.Errorf("no user with the given userID")
		}
		return err
	}

	return nil
}

func (us *UserService) DeleteUser(ctx context.Context, id string) error {
	// Check current user ID from context
	currentUserIDStr, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return fmt.Errorf("invalid logged-in user ID")
	}

	currentUserID, err := bson.ObjectIDFromHex(currentUserIDStr)
	if err != nil {
		return fmt.Errorf("invalid logged-in user ID format")
	}

	currentUser, err := us.userRepo.FindByID(ctx, currentUserID)
	if err != nil {
		return fmt.Errorf("failed to fetch logged-in user: %w", err)
	}

	if currentUser.Role != "admin" {
		return fmt.Errorf("operation not allowed: Required role admin")
	}

	// Parse target user ID to delete
	targetUserID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid user ID format")
	}

	filter := bson.M{"_id": targetUserID}

	err = us.userRepo.Delete(ctx, filter)
	if err != nil {
		return err // You already handled "not found" inside the repository
	}

	return nil
}

func (us *UserService) GetUserSessions(ctx context.Context, userID string) ([]SessionDetails, error) {
	sessionMaps, err := us.tokenRepo.FindAllSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var sessions []SessionDetails
	for _, sm := range sessionMaps {
		sessions = append(sessions, SessionDetails{
			DeviceID:  sm["deviceId"],
			IPAddress: sm["ipAddress"],
			UserAgent: sm["userAgent"],
			LastSeen:  sm["lastSeen"],
		})
	}

	return sessions, nil
}
