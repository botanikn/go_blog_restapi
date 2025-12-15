package post

import (
	"context"
	"fmt"

	"github.com/botanikn/go_blog_restapi/internal/clients/sso/grpc"
	"github.com/botanikn/go_blog_restapi/internal/domain/models"
)

type PostService struct {
	postSaver    PostSaver
	postProvider PostProvider
}

type PostSaver interface {
	SavePost(ctx context.Context, title string, content string, authorID int64) (int64, error)
}

type PostProvider interface {
	FetchAllPosts(ctx context.Context) ([]models.Post, error)
	FetchPostByID(ctx context.Context, postID int64) (models.Post, error)
}

func New(
	postSaver PostSaver,
	postProvider PostProvider,
) *PostService {
	return &PostService{
		postSaver:    postSaver,
		postProvider: postProvider,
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
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if permission.Permission != "banned" {
		localResult, err := p.postSaver.SavePost(ctx, title, content, permission.UserId)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
		return localResult, nil
	}

	return 0, fmt.Errorf("%s: insufficient permissions", op)
}

func (p *PostService) GetAll(ctx context.Context, client *grpc.Client, appId int64, token string) ([]models.Post, error) {
	const op = "PostService.GetAll"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if permission.Permission != "banned" {
		localResult, err := p.postProvider.FetchAllPosts(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return localResult, nil
	}

	return nil, fmt.Errorf("%s: insufficient permissions", op)
}

func (p *PostService) GetByID(ctx context.Context, client *grpc.Client, postID int64, appId int64, token string) (models.Post, error) {
	const op = "PostService.GetAll"
	permission, err := client.CheckPermissions(ctx, appId, token)
	if err != nil {
		return models.Post{}, fmt.Errorf("%s: %w", op, err)
	}

	if permission.Permission != "banned" {
		localResult, err := p.postProvider.FetchPostByID(ctx, postID)
		if err != nil {
			return models.Post{}, fmt.Errorf("%s: %w", op, err)
		}
		return localResult, nil
	}

	return models.Post{}, fmt.Errorf("%s: insufficient permissions", op)
}
