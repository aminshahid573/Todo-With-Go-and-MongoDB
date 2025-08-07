package services

import (
	"context"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"github.com/aminshahid573/todo-with-mongo/internal/database/models"
	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/repositories"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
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
		return nil, errors.Unauthorized("invalid userid", nil)
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return nil, errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	user, err := us.userRepo.FindByID(ctx, oid)

	return user, err
}

func (us *UserService) ChangeName(ctx context.Context, req *types.ChangeNameRequest) error {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return errors.Unauthorized("invalid userid", nil)
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	update := bson.M{"$set": bson.M{"name": req.NewName}}

	err = us.userRepo.UpdateByID(ctx, oid, update)

	return err
}

func (us *UserService) ChangePassword(ctx context.Context, req *types.ChangePasswordRequest) error {
	userId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return errors.Unauthorized("invalid userid", nil)
	}

	oid, err := bson.ObjectIDFromHex(userId)
	if err != nil {
		return errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	user, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return err
	}

	if err = utils.CheckHashedPassword(user.Password, req.OldPassword); err != nil {
		return err
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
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
		return nil, errors.BadRequest("User ID is not a valid ObjectID", err)
	}

	user, err := us.userRepo.FindByID(ctx, oid)
	return user, err
}

func (us *UserService) ActivateUser(ctx context.Context, id string) error {

	//chech role
	currentUserId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return errors.Unauthorized("Invalid user ID in context", nil)
	}

	oid, err := bson.ObjectIDFromHex(currentUserId)
	if err != nil {
		return errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	currentUser, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return nil
	}

	if currentUser.Role != "admin" {
		return errors.Forbidden("operation not allowed: required role admin", nil).WithDetails(map[string]interface{}{
			"user_id": currentUser.ID,
			"role":    currentUser.Role,
		})
	}
	oid, err = bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("User ID is not a valid ObjectID", err)
	}

	update := bson.M{"$set": bson.M{"is_active": true}}

	err = us.userRepo.UpdateByID(ctx, oid, update)

	return err
}

func (us *UserService) DeactivateUser(ctx context.Context, id string) error {

	//chech role
	currentUserId, ok := ctx.Value(middlewares.UserIDKey).(string)

	if !ok {
		return errors.Unauthorized("Invalid user ID in context", nil)
	}

	oid, err := bson.ObjectIDFromHex(currentUserId)
	if err != nil {
		return errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	currentUser, err := us.userRepo.FindByID(ctx, oid)

	if err != nil {
		return nil
	}

	if currentUser.Role != "admin" {
		return errors.Forbidden("operation not allowed: required role admin", nil).WithDetails(map[string]interface{}{
			"user_id": currentUser.ID,
			"role":    currentUser.Role,
		})
	}

	oid, err = bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("User ID is not a valid ObjectID", err)
	}

	update := bson.M{"$set": bson.M{"is_active": false}}

	err = us.userRepo.UpdateByID(ctx, oid, update)

	return err
}

func (us *UserService) DeleteUser(ctx context.Context, id string) error {
	// Check current user ID from context
	currentUserIDStr, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return errors.Unauthorized("Invalid user ID in context", nil)
	}

	currentUserID, err := bson.ObjectIDFromHex(currentUserIDStr)
	if err != nil {
		return errors.BadRequest("Logged-in user ID is not a valid ObjectID", err)
	}

	currentUser, err := us.userRepo.FindByID(ctx, currentUserID)
	if err != nil {
		return err
	}

	if currentUser.Role != "admin" {
		return errors.Forbidden("operation not allowed: required role admin", nil).WithDetails(map[string]interface{}{
			"user_id": currentUser.ID,
			"role":    currentUser.Role,
		})
	}

	// Parse target user ID to delete
	targetUserID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.BadRequest("User ID is not a valid ObjectID", err)
	}

	filter := bson.M{"_id": targetUserID}

	err = us.userRepo.Delete(ctx, filter)
	return err
}

func (us *UserService) GetUserSessions(ctx context.Context) ([]SessionDetails, error) {

	userID, ok := ctx.Value(middlewares.UserIDKey).(string)
	if !ok {
		return nil, errors.Unauthorized("Invalid user ID in context", nil)
	}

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
