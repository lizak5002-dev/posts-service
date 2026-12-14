package models

import "time"

type PostInfo struct {
	ID        uint64    `json:"id"`
	AuthorID  uint64    `json:"author_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type CommentInfo struct {
	ID        uint64    `json:"id"`
	PostID    uint64    `json:"post_id"`
	AuthorID  uint64    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type PostUpsert struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	AuthorID uint64 `json:"author_id"`
}

type CommentUpsert struct {
	PostID   uint64 `json:"post_id"`
	AuthorID uint64 `json:"author_id"`
	Content  string `json:"content"`
}

type Notification struct {
	ID        uint64    `json:"id"`
	UserID    uint64    `json:"user_id"`
	PostID    uint64    `json:"post_id"`
	CommentID uint64    `json:"comment_id"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}
