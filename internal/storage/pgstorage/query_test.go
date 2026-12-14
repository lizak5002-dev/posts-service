package pgstorage

import (
	"testing"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestGetPostQuery(t *testing.T) {
	storage := &PGstorage{}
	q := storage.GetPostQuery([]uint64{1, 2})
	sql, args, err := q.ToSql()

	assert.NoError(t, err)
	assert.Contains(t, sql, "SELECT")
	assert.Contains(t, sql, "postsInfo")
	assert.Contains(t, sql, "id")
	assert.Equal(t, []interface{}{uint64(1), uint64(2)}, args)
}

func TestGetCommentQuery(t *testing.T) {
	storage := &PGstorage{}
	q := storage.GetCommentQuery([]uint64{1, 2})
	sql, args, err := q.ToSql()

	assert.NoError(t, err)
	assert.Contains(t, sql, "SELECT")
	assert.Contains(t, sql, "commentsInfo")
	assert.Contains(t, sql, "id")
	assert.Equal(t, []interface{}{uint64(1), uint64(2)}, args)
}

func TestUpsertPostQuery(t *testing.T) {
	storage := &PGstorage{}
	posts := []*models.PostInfo{
		{AuthorID: 1, Title: "Test", Content: "Content"},
	}
	q := storage.UpsertPostQuery(posts)
	sql, _, err := q.ToSql()

	assert.NoError(t, err)
	assert.Contains(t, sql, "INSERT INTO")
	assert.Contains(t, sql, "postsInfo")
}

func TestUpsertCommentQuery(t *testing.T) {
	storage := &PGstorage{}
	comments := []*models.CommentInfo{
		{PostID: 1, AuthorID: 1, Content: "Comment"},
	}
	q := storage.UpsertCommentQuery(comments)
	sql, _, err := q.ToSql()

	assert.NoError(t, err)
	assert.Contains(t, sql, "INSERT INTO")
	assert.Contains(t, sql, "commentsInfo")
}
