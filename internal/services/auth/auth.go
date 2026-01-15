package auth

import (
	"context"
	"fmt"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
)

type AuthService struct {
	userSaver UserSaver
}

type UserSaver interface {
	SaveUser(ctx context.Context, userId int64, email string, username string) (int64, error)
}

func New(
	userSaver UserSaver,
) *AuthService {
	return &AuthService{
		userSaver: userSaver,
	}
}

func (a *AuthService) Register(ctx context.Context, client *grpc.Client, email string, username string, password string) (int64, error) {
	const op = "AuthService.Register"
	grpcResult, err := client.Register(ctx, email, password, username)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	localResult, err := a.userSaver.SaveUser(ctx, grpcResult, email, username)
	if localResult != grpcResult {
		return 0, fmt.Errorf("%s: auth.AuthService.Register: user ID mismatch between SSO and local db", op)
	}

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return localResult, nil
}

func (a *AuthService) Login(ctx context.Context, client *grpc.Client, email string, password string, appId int64) (string, error) {
	return client.Login(ctx, email, password, appId)
}

func (a *AuthService) UpdatePermission(ctx context.Context, client *grpc.Client, userId int64, permission string, appId int64, token string) error {
	return client.UpdatePermissions(ctx, userId, permission, appId, token)
}

func (a *AuthService) GetPermission(ctx context.Context, client *grpc.Client, userId int64, appId int64, token string) (string, error) {
	return client.GetPermissions(ctx, userId, appId, token)
}
