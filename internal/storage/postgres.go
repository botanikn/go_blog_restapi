package storage

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/botanikn/go_blog_restapi/internal/domain/models"
)

type Storage struct {
	DB     *sql.DB
	logger *slog.Logger
}

var (
	InternalError  = errors.New("internal server error")
	RecordNotFound = errors.New("record not found")
)

func New(db *sql.DB, logger *slog.Logger) *Storage {
	return &Storage{
		DB:     db,
		logger: logger,
	}
}

func (s *Storage) SaveUser(ctx context.Context, userId int64, email string, username string) (int64, error) {
	const op = "postgres.Storage.SaveUser"
	query := "INSERT INTO users (id, email, username) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	if err := s.DB.QueryRowContext(ctx, query, userId, email, username).Scan(&id); err != nil {
		s.logger.Error("%s: %w", op, err)
		return id, InternalError
	}
	return id, nil
}

func (s *Storage) SavePost(ctx context.Context, title string, content string, authorID int64) (int64, error) {
	const op = "postgres.Storage.SavePost"
	query := "INSERT INTO posts (title, content, author_id) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	if err := s.DB.QueryRowContext(ctx, query, title, content, authorID).Scan(&id); err != nil {
		s.logger.Error("%s: %w", op, err)
		return id, InternalError
	}
	return id, nil
}

func (s *Storage) FetchAllPosts(ctx context.Context) ([]models.Post, error) {
	const op = "postgres.Storage.FetchAllPosts"
	query := "SELECT id, title, content, author_id FROM posts"
	rows, err := s.DB.QueryContext(ctx, query)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RecordNotFound
		}
		return nil, InternalError
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID); err != nil {
			s.logger.Error("%s: %w", op, err)
			return nil, InternalError
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		s.logger.Error("%s: %w", op, err)
		return nil, InternalError
	}
	return posts, nil
}

func (s *Storage) FetchPostsByAuthorID(ctx context.Context, authorID int64) ([]models.Post, error) {
	const op = "postgres.Storage.FetchPostsByAuthorID"
	query := "SELECT id, title, content, author_id FROM posts WHERE author_id = $1"
	rows, err := s.DB.QueryContext(ctx, query, authorID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RecordNotFound
		}
		return nil, InternalError
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID); err != nil {
			s.logger.Error("%s: %w", op, err)
			return nil, InternalError
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		s.logger.Error("%s: %w", op, err)
		return nil, InternalError
	}
	return posts, nil
}

func (s *Storage) FetchPostByID(ctx context.Context, postID int64) (models.Post, error) {
	const op = "postgres.Storage.FetchPostByID"
	query := "SELECT id, title, content, author_id FROM posts WHERE id = $1"
	var post models.Post
	if err := s.DB.QueryRowContext(ctx, query, postID).Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID); err != nil {
		s.logger.Error("%s: %w", op, err)
		if errors.Is(err, sql.ErrNoRows) {
			return models.Post{}, RecordNotFound
		}
		return models.Post{}, InternalError
	}
	return post, nil
}

func (s *Storage) DeletePost(ctx context.Context, postID int64) error {
	const op = "postgres.Storage.DeletePost"
	query := "DELETE FROM posts WHERE id = $1"
	_, err := s.DB.ExecContext(ctx, query, postID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		return InternalError
	}
	return nil
}

func (s *Storage) UpdatePost(ctx context.Context, postID int64, title string, content string) error {
	const op = "postgres.Storage.UpdatePost"
	query := "UPDATE posts SET title = $1, content = $2 WHERE id = $3"
	_, err := s.DB.ExecContext(ctx, query, title, content, postID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		return InternalError
	}
	return nil
}

func (s *Storage) SaveComment(ctx context.Context, postID int64, content string, authorID int64) (int64, error) {
	const op = "postgres.Storage.SaveComment"
	query := "INSERT INTO comments (post_id, content, author_id) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	if err := s.DB.QueryRowContext(ctx, query, postID, content, authorID).Scan(&id); err != nil {
		return id, InternalError
	}
	return id, nil
}

func (s *Storage) FetchAllCommentsByPostID(ctx context.Context, postID int64) ([]models.Comment, error) {
	const op = "postgres.Storage.FetchAllCommentsByPostID"
	query := "SELECT id, post_id, content, author_id, created_at, updated_at FROM comments WHERE post_id = $1"
	rows, err := s.DB.QueryContext(ctx, query, postID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, RecordNotFound
		}
		return nil, InternalError
	}

	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		if err := rows.Scan(&comment.ID, &comment.PostID, &comment.Content, &comment.AuthorID, &comment.CreatedAt, &comment.UpdatedAt); err != nil {
			s.logger.Error("%s: %w", op, err)
			return nil, InternalError
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		s.logger.Error("%s: %w", op, err)
		return nil, InternalError
	}
	return comments, nil
}

func (s *Storage) FetchCommentById(ctx context.Context, commentID int64) (models.Comment, error) {
	const op = "postgres.Storage.FetchCommentById"
	query := "SELECT id, post_id, content, author_id, created_at, updated_at FROM comments WHERE id = $1"
	var comment models.Comment
	if err := s.DB.QueryRowContext(ctx, query, commentID).Scan(&comment.ID, &comment.PostID, &comment.Content, &comment.AuthorID, &comment.CreatedAt, &comment.UpdatedAt); err != nil {
		s.logger.Error("%s: %w", op, err)
		if errors.Is(err, sql.ErrNoRows) {
			return models.Comment{}, RecordNotFound
		}
		return models.Comment{}, InternalError
	}
	return comment, nil
}

func (s *Storage) DeleteComment(ctx context.Context, commentID int64) error {
	const op = "postgres.Storage.DeleteComment"
	query := "DELETE FROM comments WHERE id = $1"
	_, err := s.DB.ExecContext(ctx, query, commentID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		return InternalError
	}
	return nil
}

func (s *Storage) UpdateComment(ctx context.Context, commentID int64, content string) error {
	const op = "postgres.Storage.UpdateComment"
	query := "UPDATE comments SET content = $1, updated_at = NOW() WHERE id = $2"
	_, err := s.DB.ExecContext(ctx, query, content, commentID)
	if err != nil {
		s.logger.Error("%s: %w", op, err)
		return InternalError
	}
	return nil
}
