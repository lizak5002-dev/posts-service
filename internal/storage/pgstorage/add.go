package pgstorage

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/lizak5002-dev/posts-service/internal/models"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

func (storage *PGstorage) UpsertPostInfo(ctx context.Context, postInfos []*models.PostInfo) error {
	query := storage.UpsertPostQuery(postInfos)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exec query")
	}
	return err
}

func (storage *PGstorage) UpsertPostQuery(postInfos []*models.PostInfo) squirrel.Sqlizer {
	infos := lo.Map(postInfos, func(info *models.PostInfo, _ int) *PostInfo {
		return &PostInfo{
			AuthorID: info.AuthorID,
			Title:    info.Title,
			Content:  info.Content,
		}
	})

	q := squirrel.Insert(postsTableName).Columns(postAuthorIDColumnName, postTitleСolumnName, postContentСolumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range infos {
		q = q.Values(info.AuthorID, info.Title, info.Content)
	}
	return q
}

func (storage *PGstorage) UpsertCommentInfo(ctx context.Context, commentInfos []*models.CommentInfo) error {
	query := storage.UpsertCommentQuery(commentInfos)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exec query")
	}
	return err
}

func (storage *PGstorage) UpsertCommentQuery(commentInfos []*models.CommentInfo) squirrel.Sqlizer {
	infos := lo.Map(commentInfos, func(info *models.CommentInfo, _ int) *CommentInfo {
		return &CommentInfo{
			PostID:   info.PostID,
			AuthorID: info.AuthorID,
			Content:  info.Content,
		}
	})

	q := squirrel.Insert(commentsTableName).Columns(commentPostIDColumnName, commentAuthorIDColumnName, commentContentColumnName).
		PlaceholderFormat(squirrel.Dollar)
	for _, info := range infos {
		q = q.Values(info.PostID, info.AuthorID, info.Content)
	}
	return q
}
