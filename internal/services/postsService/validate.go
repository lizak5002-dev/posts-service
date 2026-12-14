package postsService

import (
	"errors"

	"github.com/lizak5002-dev/posts-service/internal/models"
)

func (s *PostService) validateInfo(postsInfos []*models.PostInfo) error {
	for _, info := range postsInfos {
		if len(info.Title) <= s.minTitleLen || len(info.Title) >= s.maxTitleLen {
			return errors.New("Заголовок не должен быть пустым и не должен превышать 200 символов")
		}
		if len(info.Content) <= s.minCommentLen || len(info.Content) >= s.maxCommentLen {
			return errors.New("Текст поста не должен быть пустым и не должен превышать 2000 символов")
		}
	}
	return nil
}

func (s *PostService) validateComment(comments []*models.CommentInfo) error {
	for _, info := range comments {
		if len(info.Content) <= s.minCommentLen || len(info.Content) >= s.maxCommentLen {
			return errors.New("Текст комментария не должен быть пустым и не должен превышать 2000 символов")
		}
	}
	return nil
}
