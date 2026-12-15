package postsService

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	producermocks "github.com/lizak5002-dev/posts-service/internal/producer/mocks"
	"github.com/lizak5002-dev/posts-service/internal/services/postsService/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type PostServiceSuite struct {
	suite.Suite
	ctx         context.Context
	postStorage *mocks.MockPostStorage
	postService *PostService
}

func (s *PostServiceSuite) SetupTest() {
	s.postStorage = mocks.NewMockPostStorage(s.T())
	s.ctx = context.Background()
	s.postService = NewPostService(s.ctx, s.postStorage, nil, nil, 0, 100, 0, 2000)
}

func (s *PostServiceSuite) TestUpsertSuccess() {
	postsInfos := []*models.PostInfo{
		{
			ID:        1,
			AuthorID:  1,
			Title:     "Test post",
			Content:   "Test post content",
			CreatedAt: time.Now(),
		},
	}

	s.postStorage.EXPECT().UpsertPostInfo(s.ctx, postsInfos).Return(nil)

	err := s.postService.UpsertPostInfo(s.ctx, postsInfos)

	assert.NilError(s.T(), err)

}

func (s *PostServiceSuite) TestUpsertStorageError() {
	postsInfos := []*models.PostInfo{
		{
			ID:        1,
			AuthorID:  1,
			Title:     "Test post",
			Content:   "Test post content",
			CreatedAt: time.Now(),
		},
	}
	wantErr := errors.New("error")

	s.postStorage.EXPECT().UpsertPostInfo(s.ctx, postsInfos).Return(wantErr)

	err := s.postService.UpsertPostInfo(s.ctx, postsInfos)

	assert.ErrorIs(s.T(), err, wantErr)

}

func (s *PostServiceSuite) TestUpsertEmptyTitleError() {
	postsInfos := []*models.PostInfo{
		{
			ID:        1,
			AuthorID:  1,
			Title:     "",
			Content:   "Test post content",
			CreatedAt: time.Now(),
		},
	}

	err := s.postService.UpsertPostInfo(s.ctx, postsInfos)

	assert.Check(s.T(), err != nil)

}

func (s *PostServiceSuite) TestUpsertCommentSuccess() {
	comments := []*models.CommentInfo{
		{
			ID:        1,
			PostID:    1,
			AuthorID:  1,
			Content:   "Test comment",
			CreatedAt: time.Now(),
		},
	}

	s.postStorage.EXPECT().UpsertCommentInfo(s.ctx, comments).Return(nil)

	err := s.postService.UpsertCommentInfo(s.ctx, comments)

	assert.NilError(s.T(), err)
}

func (s *PostServiceSuite) TestUpsertCommentStorageError() {
	comments := []*models.CommentInfo{
		{
			ID:        1,
			PostID:    1,
			AuthorID:  1,
			Content:   "Test comment",
			CreatedAt: time.Now(),
		},
	}
	wantErr := errors.New("error")

	s.postStorage.EXPECT().UpsertCommentInfo(s.ctx, comments).Return(wantErr)

	err := s.postService.UpsertCommentInfo(s.ctx, comments)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *PostServiceSuite) TestUpsertCommentEmptyContentError() {
	comments := []*models.CommentInfo{
		{
			ID:        1,
			PostID:    1,
			AuthorID:  1,
			Content:   "",
			CreatedAt: time.Now(),
		},
	}

	err := s.postService.UpsertCommentInfo(s.ctx, comments)

	assert.Check(s.T(), err != nil)
}

func (s *PostServiceSuite) TestCreateCommentSuccess() {
	mockProducer := producermocks.NewMockCommentProducer(s.T())
	s.postService.commentProducer = mockProducer

	comment := &models.CommentInfo{
		ID:        1,
		PostID:    1,
		AuthorID:  1,
		Content:   "Test comment",
		CreatedAt: time.Now(),
	}

	s.postStorage.EXPECT().UpsertCommentInfo(s.ctx, []*models.CommentInfo{comment}).Return(nil)
	mockProducer.EXPECT().Publish(s.ctx, mock.Anything).Return(nil)

	err := s.postService.CreateComment(s.ctx, comment)

	assert.NilError(s.T(), err)
}

func (s *PostServiceSuite) TestCreateCommentStorageError() {
	mockProducer := producermocks.NewMockCommentProducer(s.T())
	s.postService.commentProducer = mockProducer

	comment := &models.CommentInfo{
		ID:        1,
		PostID:    1,
		AuthorID:  1,
		Content:   "Test comment",
		CreatedAt: time.Now(),
	}
	wantErr := errors.New("storage error")

	s.postStorage.EXPECT().UpsertCommentInfo(s.ctx, []*models.CommentInfo{comment}).Return(wantErr)

	err := s.postService.CreateComment(s.ctx, comment)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *PostServiceSuite) TestCreateCommentPublishError() {
	mockProducer := producermocks.NewMockCommentProducer(s.T())
	s.postService.commentProducer = mockProducer

	comment := &models.CommentInfo{
		ID:        1,
		PostID:    1,
		AuthorID:  1,
		Content:   "Test comment",
		CreatedAt: time.Now(),
	}
	publishErr := errors.New("publish error")

	s.postStorage.EXPECT().UpsertCommentInfo(s.ctx, []*models.CommentInfo{comment}).Return(nil)
	mockProducer.EXPECT().Publish(s.ctx, mock.Anything).Return(publishErr)

	err := s.postService.CreateComment(s.ctx, comment)
	assert.NilError(s.T(), err)
}

func TestExampleTestSuite(t *testing.T) {
	suite.Run(t, new(PostServiceSuite))
}
