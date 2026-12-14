package postsService

import (
	"errors"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *PostServiceSuite) TestGetPostInfoByIDsSuccess() {
	posts := []*models.PostInfo{
		{ID: 1, AuthorID: 1, Title: "Test", Content: "Content", CreatedAt: time.Now()},
	}
	s.postStorage.EXPECT().GetPostInfoByIDs(s.ctx, []uint64{1}).Return(posts, nil)

	result, err := s.postService.GetPostInfoByIDs(s.ctx, []uint64{1})

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(result), 1)
}

func (s *PostServiceSuite) TestGetPostInfoByIDsStorageError() {
	wantErr := errors.New("error")
	s.postStorage.EXPECT().GetPostInfoByIDs(s.ctx, []uint64{1}).Return(nil, wantErr)

	_, err := s.postService.GetPostInfoByIDs(s.ctx, []uint64{1})

	assert.ErrorIs(s.T(), err, wantErr)
}
