package service

import (
	"context"
	"fmt"
	"github.com/weeweeshka/comments/internal/domain/models"
	"go.uber.org/zap"
)

type Comments struct {
	logr *zap.Logger
	repo CommentsRepo
}

type CommentsRepo interface {
	CreateCommentDB(ctx context.Context, filmID int32, title string, content string) (int32, error)
	GetCommentsDB(ctx context.Context, commentID int32) ([]models.Comment, error)
	DeleteCommentDB(ctx context.Context, commentID int32) (bool, error)
}

func NewComments(logger *zap.Logger, repo CommentsRepo) *Comments {
	return &Comments{logr: logger, repo: repo}
}

func (c *Comments) CreateComment(ctx context.Context, filmID int32, title string, content string) (int32, error) {

	commentID, err := c.repo.CreateCommentDB(ctx, filmID, title, content)
	if err != nil {
		return 0, fmt.Errorf("create comment: %w", err)
	}
	return commentID, nil
}

func (c *Comments) GetComments(ctx context.Context, filmID int32) ([]models.Comment, error) {

	comments, err := c.repo.GetCommentsDB(ctx, filmID)
	if err != nil {
		return nil, fmt.Errorf("get comments: %w", err)
	}
	return comments, nil
}

func (c *Comments) DeleteComment(ctx context.Context, commentID int32) (bool, error) {

	success, err := c.repo.DeleteCommentDB(ctx, commentID)
	if err != nil {
		return false, fmt.Errorf("delete comment: %w", err)
	}
	return success, nil

}
