package repository

import (
	"context"
	"database/sql"
	"errors"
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

func (r *SQLitePostRepository) Find(ctx context.Context, id uint) (domain.Post, error) {
	var post domain.Post
	err := r.db.GetContext(ctx, &post, "SELECT * FROM post WHERE id = $1", id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return post, domain.ErrNotFound
		}
		return post, fmt.Errorf("SQLitePostRepository.Find: %w", err)
	}

	return post, nil
}

func (r *SQLitePostRepository) Insert(ctx context.Context, post domain.Post) error {
	_, err := r.db.NamedExecContext(ctx, "INSERT INTO post (title, body) VALUES (:title, :body)", post)

	if err != nil {
		return fmt.Errorf("SQLitePostRepository.Insert: %w", err)
	}

	return nil
}

func (r *SQLitePostRepository) Delete(ctx context.Context, id uint) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM post WHERE id = $1", id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("SQLitePostRepository.Delete: %w", err)
	}

	return nil
}
