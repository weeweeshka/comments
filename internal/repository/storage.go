package repository

import (
	"context"
	"fmt"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/weeweeshka/comments/internal/domain/models"
	"go.uber.org/zap"
	"time"
)

type Storage struct {
	db *pgxpool.Pool
}

func configurationPool(config *pgxpool.Config) {
	config.MaxConns = int32(20)
	config.MinConns = int32(5)
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute
	config.HealthCheckPeriod = time.Minute
	config.ConnConfig.ConnectTimeout = 5 * time.Second
}

func NewStorage(connString string, logr *zap.Logger) (*Storage, error) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	configurationPool(config)

	dbPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}
	logr.Info("connected to database", zap.String("path to db", connString))

	return &Storage{db: dbPool}, nil
}

func (s *Storage) CreateCommentDB(ctx context.Context, filmID int32, title string, content string) (int32, error) {
	var commentID int32

	err := s.db.QueryRow(ctx, `INSERT INTO comments(filmID, title, content) VALUES ($1, $2, $3) RETURNING id`, filmID, title, content).Scan(&commentID)
	if err != nil {
		return 0, fmt.Errorf("error creating comment: %w", err)
	}
	return commentID, nil
}

func (s *Storage) GetCommentsDB(ctx context.Context, commentID int32) ([]models.Comment, error) {
	var comments []models.Comment

	err := s.db.QueryRow(ctx, `SELECT * FROM comments WHERE id = $1`, commentID).Scan(&comments)
	if err != nil {
		return nil, fmt.Errorf("error getting comments: %w", err)
	}
	return comments, nil
}

func (s *Storage) DeleteCommentDB(ctx context.Context, commentID int32) (bool, error) {

	_, err := s.db.Exec(ctx, `DELETE FROM comments WHERE id = $1`, commentID)
	if err != nil {
		return false, fmt.Errorf("error deleting comment: %w", err)
	}

	return true, nil
}
