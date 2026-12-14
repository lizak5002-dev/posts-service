package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error) {
	query := storage.GetPostQuery(IDs)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	var posts []*models.PostInfo
	for rows.Next() {
		var p models.PostInfo
		if err := rows.Scan(&p.ID, &p.AuthorID, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

func (storage *PGstorage) GetPostQuery(IDs []uint64) squirrel.Sqlizer {
	q := squirrel.Select(postIDColumnName, postAuthorIDColumnName, postTitleСolumnName, postContentСolumnName, postCreatedAtColumnName).From(postsTableName).
		Where(squirrel.Eq{postIDColumnName: IDs}).PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) GetCommentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.CommentInfo, error) {
	query := storage.GetCommentQuery(IDs)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	var comments []*models.CommentInfo
	for rows.Next() {
		var c models.CommentInfo
		if err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &c.Content, &c.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		comments = append(comments, &c)
	}
	return comments, nil
}

func (storage *PGstorage) GetCommentQuery(IDs []uint64) squirrel.Sqlizer {
	q := squirrel.Select(commentIDColumnName, commentPostIDColumnName, commentAuthorIDColumnName, commentContentColumnName, commentCreatedAtColumnName).From(commentsTableName).
		Where(squirrel.Eq{commentIDColumnName: IDs}).PlaceholderFormat(squirrel.Dollar)
	return q
}
