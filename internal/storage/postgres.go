package storage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/botanikn/go_blog_restapi/internal/domain/models"
)

type Storage struct {
	DB *sql.DB
}

func New(db *sql.DB) *Storage {
	return &Storage{
		DB: db,
	}
}

func (s *Storage) SaveUser(ctx context.Context, userId int64, email string, username string) (int64, error) {
	const op = "postgres.Storage.SaveUser"
	query := "INSERT INTO users (id, email, username) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	if err := s.DB.QueryRowContext(ctx, query, userId, email, username).Scan(&id); err != nil && userId != id {
		return id, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (s *Storage) SavePost(ctx context.Context, title string, content string, authorID int64) (int64, error) {
	const op = "postgres.Storage.SavePost"
	query := "INSERT INTO posts (title, content, author_id) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	if err := s.DB.QueryRowContext(ctx, query, title, content, authorID).Scan(&id); err != nil {
		return id, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

func (s *Storage) FetchAllPosts(ctx context.Context) ([]models.Post, error) {
	const op = "postgres.Storage.FetchAllPosts"
	query := "SELECT id, title, content, author_id FROM posts"
	rows, err := s.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return posts, nil
}

func (s *Storage) FetchPostByID(ctx context.Context, postID int64) (models.Post, error) {
	const op = "postgres.Storage.FetchPostByID"
	query := "SELECT id, title, content, author_id FROM posts WHERE id = $1"
	var post models.Post
	if err := s.DB.QueryRowContext(ctx, query, postID).Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID); err != nil {
		if err == sql.ErrNoRows {
			return post, fmt.Errorf("%s: post not found: %w", op, err)
		}
		return post, fmt.Errorf("%s: %w", op, err)
	}
	return post, nil
}
