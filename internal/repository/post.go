package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/domain"
)

type SQLitePostRepository struct {
	db *sqlx.DB
}

func NewSQLitePostRepository(db *sqlx.DB) *SQLitePostRepository {
	return &SQLitePostRepository{db: db}
}

func (r *SQLitePostRepository) List(ctx context.Context) ([]domain.Post, error) {
	posts := []domain.Post{}

	err := r.db.SelectContext(ctx, &posts, "SELECT * FROM post")
	if err != nil {
		return posts, fmt.Errorf("SQLitePostRepository.List: %w", err)
	}

	return posts, nil
}
