package postsService

import (
	"strings"

	"github.com/lizak5002-dev/posts-service/internal/models"
	"gotest.tools/v3/assert"
)

func (s *PostServiceSuite) TestValidatePostInfoTooLongTitle() {
	posts := []*models.PostInfo{
		{Title: strings.Repeat("a", 101), Content: "ok"},
	}

	err := s.postService.validateInfo(posts)

	assert.Check(s.T(), err != nil)
}

func (s *PostServiceSuite) TestValidatePostInfoTooLongContent() {
	posts := []*models.PostInfo{
		{Title: "ok", Content: strings.Repeat("a", 2001)},
	}

	err := s.postService.validateInfo(posts)

	assert.Check(s.T(), err != nil)
}

func (s *PostServiceSuite) TestValidateCommentTooLongContent() {
	comments := []*models.CommentInfo{
		{Content: strings.Repeat("a", 2001)},
	}

	err := s.postService.validateComment(comments)

	assert.Check(s.T(), err != nil)
}
