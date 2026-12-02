package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/domain"
	"go.uber.org/zap"
)

type SQLitePostRepository struct {
	db  *sqlx.DB
	log *zap.Logger
}

func NewSQLitePostRepository(db *sqlx.DB, log *zap.Logger) *SQLitePostRepository {
	return &SQLitePostRepository{db: db, log: log}
}

func (r *SQLitePostRepository) List(ctx context.Context) ([]domain.Post, error) {
	posts := []domain.Post{}

	err := r.db.SelectContext(ctx, &posts, "SELECT * FROM post")
	if err != nil {
		r.log.Error("error while selecting posts:", zap.Error(err))
	}

	return posts, err
}
