package grpc

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	ssov1 "github.com/botanikn/protos/gen/go/sso"
	"github.com/golang-jwt/jwt/v5"
	grpclog "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	grpcretry "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Client struct {
	api ssov1.AuthClient
}

type PermissionResponse struct {
	Permission string
	UserId     int64
}

var (
	ErrorTokenExpired = errors.New("token has been expired")
)

func New(
	ctx context.Context,
	log *slog.Logger,
	addr string,
	timeout time.Duration,
	retriesCount int,
) (*Client, error) {
	const op = "grpc.New"

	retryOpts := []grpcretry.CallOption{
		grpcretry.WithCodes(codes.NotFound, codes.Aborted, codes.DeadlineExceeded),
		grpcretry.WithMax(uint(retriesCount)),
		grpcretry.WithPerRetryTimeout(timeout),
	}

	logOpts := []grpclog.Option{
		grpclog.WithLogOnEvents(grpclog.PayloadReceived, grpclog.PayloadSent),
	}

	cc, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			grpclog.UnaryClientInterceptor(InterceptorLogger(log), logOpts...),
			grpcretry.UnaryClientInterceptor(retryOpts...),
		),
	)

	if err != nil {
		return nil, err
	}

	return &Client{
		api: ssov1.NewAuthClient(cc),
	}, nil

}

func (c *Client) Register(ctx context.Context, email string, password string, username string) (int64, error) {
	const op = "grpc.Register"

	resp, err := c.api.Register(ctx, &ssov1.RegisterRequest{
		Email:    email,
		Username: username,
		Password: password,
	})

	if err != nil {
		return 0, err
	}

	return resp.UserId, nil
}

func (c *Client) Login(ctx context.Context, email string, password string, appId int64) (string, error) {
	const op = "grpc.Login"

	resp, err := c.api.Login(ctx, &ssov1.LoginRequest{
		Email:    email,
		Password: password,
		AppId:    appId,
	})

	if err != nil {
		return "", err
	}

	return resp.Token, nil
}

func (c *Client) CheckPermissions(ctx context.Context, appId int64, token string) (PermissionResponse, error) {
	const op = "grpc.CheckPermissions"

	md := metadata.Pairs("authorization", "Bearer "+token)
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := c.api.CheckPermissionsByJwt(ctx, &ssov1.PermissionsByJwtRequest{
		AppId: appId,
	})

	if err != nil {
		if st, ok := status.FromError(err); ok {
			if st.Code() == codes.Unauthenticated && strings.Contains(st.Message(), jwt.ErrTokenExpired.Error()) {
				return PermissionResponse{}, ErrorTokenExpired
			}
		}
		return PermissionResponse{}, err
	}

	return PermissionResponse{
		Permission: resp.Permission,
		UserId:     resp.UserId,
	}, nil
}

func (c *Client) UpdatePermissions(ctx context.Context, userId int64, permission string, appId int64, token string) error {
	const op = "grpc.UpdatePermissions"

	md := metadata.Pairs("authorization", "Bearer "+token)
	ctx = metadata.NewOutgoingContext(ctx, md)

	_, err := c.api.UpdatePermissions(ctx, &ssov1.UpdatePermissionsRequest{
		UserId:     userId,
		Permission: permission,
		AppId:      appId,
	})

	if err != nil {
		return err
	}

	return nil
}

func (c *Client) GetPermissions(ctx context.Context, userId int64, appId int64, token string) (string, error) {
	const op = "grpc.GetPermissions"

	md := metadata.Pairs("authorization", "Bearer "+token)
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := c.api.GetPermissionsByUserId(ctx, &ssov1.PermissionsByUserIdRequest{
		UserId: userId,
		AppId:  appId,
	})

	if err != nil {
		return "", err
	}

	return resp.Permission, nil
}

func InterceptorLogger(l *slog.Logger) grpclog.Logger {
	return grpclog.LoggerFunc(func(ctx context.Context, lvl grpclog.Level, msg string, fields ...any) {
		l.Log(ctx, slog.Level(lvl), msg, fields...)
	})
}
