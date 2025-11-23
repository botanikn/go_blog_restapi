package models

import "time"

type Comment struct {
	ID        int
	PostID    int
	AuthorID  int
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}
