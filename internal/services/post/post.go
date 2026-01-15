package post

import (
	"context"
	"errors"
	"log/slog"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/domain/models"
	"github.com/botanikn/go_blog_restapi/internal/services"
	"github.com/botanikn/go_blog_restapi/internal/storage"
)

type PostService struct {
	postSaver    PostSaver
	postProvider PostProvider
	postModifier PostModifier
	postDeleter  PostDeleter
	logger       *slog.Logger
}

type PostSaver interface {
	SavePost(ctx context.Context, title string, content string, authorID int64) (int64, error)
}

type PostProvider interface {
	FetchAllPosts(ctx context.Context) ([]models.Post, error)
	FetchPostsByAuthorID(ctx context.Context, authorID int64) ([]models.Post, error)
	FetchPostByID(ctx context.Context, postID int64) (models.Post, error)
}

type PostModifier interface {
	UpdatePost(ctx context.Context, postID int64, title string, content string) error
}

type PostDeleter interface {
	DeletePost(ctx context.Context, postID int64) error
}

func New(
	postSaver PostSaver,
	postProvider PostProvider,
	PostModifier PostModifier,
	PostDeleter PostDeleter,
	logger *slog.Logger,
) *PostService {
	return &PostService{
		postSaver:    postSaver,
		postProvider: postProvider,
		logger:       logger,
	}
}

func (p *PostService) Post(
	ctx context.Context,
	client *grpc.Client,
	title string,
	content string,
	appId int64,
	token string) (int64, error) {
	const op = "PostService.Post"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return 0, services.ErrorTokenExpired
		}

		return 0, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := p.postSaver.SavePost(ctx, title, content, permission.UserId)
		if err != nil {
			p.logger.Error("%s: %w", op, err)
			return 0, err
		}
		return localResult, nil
	}

	p.logger.Error("%s: user has been banned", op)
	return 0, services.ErrorPermissionDenied
}

func (p *PostService) GetAll(ctx context.Context, client *grpc.Client, appId int64, token string) ([]models.Post, error) {
	const op = "PostService.GetAll"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return nil, services.ErrorTokenExpired
		}
		return nil, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := p.postProvider.FetchAllPosts(ctx)
		if err != nil {
			p.logger.Error("%s: %w", op, err)
			if errors.Is(err, storage.RecordNotFound) {
				return nil, nil
			}
			return nil, err
		}
		return localResult, nil
	}

	p.logger.Error("%s: user has been banned", op)
	return nil, services.ErrorPermissionDenied
}

func (p *PostService) GetPostsByAuthorID(ctx context.Context, client *grpc.Client, authorID int64, appId int64, token string) ([]models.Post, error) {
	const op = "PostService.GetPostsByAuthorID"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return nil, services.ErrorTokenExpired
		}
		return nil, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := p.postProvider.FetchPostsByAuthorID(ctx, authorID)
		if err != nil {
			p.logger.Error("%s: %w", op, err)
			if errors.Is(err, storage.RecordNotFound) {
				return nil, nil
			}
			return nil, services.InternalError
		}
		return localResult, nil
	}

	p.logger.Error("%s: user has been banned", op)
	return nil, services.ErrorPermissionDenied
}

func (p *PostService) GetByID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) (models.Post, error) {
	const op = "PostService.GetAll"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return models.Post{}, services.ErrorTokenExpired
		}
		return models.Post{}, services.ErrorPermissionDenied
	}

	if permission.Permission != "banned" {
		localResult, err := p.postProvider.FetchPostByID(ctx, postID)
		if err != nil {
			p.logger.Error("%s: %w", op, err)
			if errors.Is(err, storage.RecordNotFound) {
				return models.Post{}, nil
			}
			return models.Post{}, err
		}
		return localResult, nil
	}

	p.logger.Error("%s: user has been banned", op)
	return models.Post{}, services.ErrorPermissionDenied
}

func (p *PostService) UpdatePost(ctx context.Context, client *grpc.Client, postID int64, title string, content string, appId int64, token string) error {
	const op = "PostService.UpdatePost"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return services.ErrorTokenExpired
		}
		return services.ErrorPermissionDenied
	}

	post, err := p.postProvider.FetchPostByID(ctx, postID)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		return err
	}

	if permission.Permission != "admin" || permission.UserId != int64(post.AuthorID) {
		p.logger.Error("%s: insufficient permissions", op)
		return services.ErrorPermissionDenied
	}

	err = p.postModifier.UpdatePost(ctx, postID, title, content)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		return err
	}
	return nil
}

func (p *PostService) DeletePost(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) error {
	const op = "PostService.DeletePost"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		if errors.Is(err, grpc.ErrorTokenExpired) {
			return services.ErrorTokenExpired
		}
		return services.ErrorPermissionDenied
	}

	post, err := p.postProvider.FetchPostByID(ctx, postID)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		return err
	}

	if permission.Permission != "admin" || permission.UserId != int64(post.AuthorID) {
		p.logger.Error("%s: insufficient permissions", op)
		return services.ErrorPermissionDenied
	}

	err = p.postDeleter.DeletePost(ctx, postID)
	if err != nil {
		p.logger.Error("%s: %w", op, err)
		return err
	}
	return nil
}
