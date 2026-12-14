package pgstorage

import "time"

type PostInfo struct {
	ID       uint64 `db:"id"`
	AuthorID uint64 `db:"author_id"`
	Title    string `db:"title"`
	Content  string `db:"content"`
}

const (
	postsTableName = "postsInfo"

	postIDColumnName        = "id"
	postAuthorIDColumnName  = "author_id"
	postTitleСolumnName     = "title"
	postContentСolumnName   = "content"
	postCreatedAtColumnName = "created_at"

	commentsTableName = "commentsInfo"

	commentIDColumnName        = "id"
	commentPostIDColumnName    = "post_id"
	commentAuthorIDColumnName  = "author_id"
	commentContentColumnName   = "content"
	commentCreatedAtColumnName = "created_at"
)

type CommentInfo struct {
	ID        uint64    `db:"id"`
	PostID    uint64    `db:"post_id"`
	AuthorID  uint64    `db:"author_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}
