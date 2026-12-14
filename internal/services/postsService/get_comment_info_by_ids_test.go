package postsService

import (
	"errors"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *PostServiceSuite) TestGetCommentInfoByIDsSuccess() {
	comments := []*models.CommentInfo{
		{ID: 1, PostID: 1, AuthorID: 1, Content: "Comment", CreatedAt: time.Now()},
	}
	s.postStorage.EXPECT().GetCommentInfoByIDs(s.ctx, []uint64{1}).Return(comments, nil)

	result, err := s.postService.GetCommentInfoByIDs(s.ctx, []uint64{1})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(result), 1)
}

func (s *PostServiceSuite) TestGetCommentInfoByIDsStorageError() {
	wantErr := errors.New("error")
	s.postStorage.EXPECT().GetCommentInfoByIDs(s.ctx, []uint64{1}).Return(nil, wantErr)

	_, err := s.postService.GetCommentInfoByIDs(s.ctx, []uint64{1})

	assert.ErrorIs(s.T(), err, wantErr)
}
