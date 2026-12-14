package postsserviceapi

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lizak5002-dev/posts-service/internal/models"
	pbmodels "github.com/lizak5002-dev/posts-service/internal/pb/models"
	"github.com/lizak5002-dev/posts-service/internal/pb/posts_api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockPostService struct {
	mock.Mock
}

func (m *mockPostService) GetPostInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.PostInfo, error) {
	args := m.Called(ctx, IDs)
	return args.Get(0).([]*models.PostInfo), args.Error(1)
}

func (m *mockPostService) UpsertPostInfo(ctx context.Context, postInfos []*models.PostInfo) error {
	args := m.Called(ctx, postInfos)
	return args.Error(0)
}

func (m *mockPostService) GetCommentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.CommentInfo, error) {
	args := m.Called(ctx, IDs)
	return args.Get(0).([]*models.CommentInfo), args.Error(1)
}

func (m *mockPostService) UpsertCommentInfo(ctx context.Context, commentInfos []*models.CommentInfo) error {
	args := m.Called(ctx, commentInfos)
	return args.Error(0)
}

func TestGetPostInfoByIDs(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	posts := []*models.PostInfo{
		{ID: 1, AuthorID: 1, Title: "Test", Content: "Content", CreatedAt: time.Now()},
	}
	mockService.On("GetPostInfoByIDs", mock.Anything, []uint64{1}).Return(posts, nil)

	resp, err := api.GetPostInfoByIDs(context.Background(), &posts_api.GetPostInfoByIDsRequest{Ids: []uint64{1}})

	assert.NoError(t, err)
	assert.Len(t, resp.PostInfos, 1)
}

func TestGetPostInfoByIDsError(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("GetPostInfoByIDs", mock.Anything, []uint64{1}).Return([]*models.PostInfo{}, errors.New("error"))

	_, err := api.GetPostInfoByIDs(context.Background(), &posts_api.GetPostInfoByIDsRequest{Ids: []uint64{1}})

	assert.Error(t, err)
}

func TestUpsertPostInfos(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("UpsertPostInfo", mock.Anything, mock.Anything).Return(nil)

	_, err := api.UpsertPostInfos(context.Background(), &posts_api.GetPostInfoUpsertRequest{
		Posts: []*pbmodels.PostsUpsertModel{{Title: "Test", Content: "Content", AuthorId: 1}},
	})

	assert.NoError(t, err)
}

func TestUpsertPostInfosError(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("UpsertPostInfo", mock.Anything, mock.Anything).Return(errors.New("error"))

	_, err := api.UpsertPostInfos(context.Background(), &posts_api.GetPostInfoUpsertRequest{
		Posts: []*pbmodels.PostsUpsertModel{{Title: "Test", Content: "Content", AuthorId: 1}},
	})

	assert.Error(t, err)
}

func TestGetCommentInfoByIDs(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	comments := []*models.CommentInfo{
		{ID: 1, PostID: 1, AuthorID: 1, Content: "Comment", CreatedAt: time.Now()},
	}
	mockService.On("GetCommentInfoByIDs", mock.Anything, []uint64{1}).Return(comments, nil)

	resp, err := api.GetCommentInfoByIDs(context.Background(), &posts_api.GetCommentInfoByIDsRequest{Ids: []uint64{1}})

	assert.NoError(t, err)
	assert.Len(t, resp.CommentInfos, 1)
}

func TestGetCommentInfoByIDsError(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("GetCommentInfoByIDs", mock.Anything, []uint64{1}).Return([]*models.CommentInfo{}, errors.New("error"))

	_, err := api.GetCommentInfoByIDs(context.Background(), &posts_api.GetCommentInfoByIDsRequest{Ids: []uint64{1}})

	assert.Error(t, err)
}

func TestUpsertCommentInfos(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("UpsertCommentInfo", mock.Anything, mock.Anything).Return(nil)

	_, err := api.UpsertCommentInfos(context.Background(), &posts_api.GetCommentInfoUpsertRequest{
		Comments: []*pbmodels.CommentsUpsertModel{{PostId: 1, AuthorId: 1, Content: "Comment"}},
	})

	assert.NoError(t, err)
}

func TestUpsertCommentInfosError(t *testing.T) {
	mockService := new(mockPostService)
	api := NewPostServiceAPI(mockService)

	mockService.On("UpsertCommentInfo", mock.Anything, mock.Anything).Return(errors.New("error"))

	_, err := api.UpsertCommentInfos(context.Background(), &posts_api.GetCommentInfoUpsertRequest{
		Comments: []*pbmodels.CommentsUpsertModel{{PostId: 1, AuthorId: 1, Content: "Comment"}},
	})

	assert.Error(t, err)
}
