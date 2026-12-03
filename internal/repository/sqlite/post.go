package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/mvaydev/go-crud/internal/domain"
)

type PostRepository struct {
	db *sqlx.DB
}

func NewPost(db *sqlx.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) List(ctx context.Context) ([]domain.Post, error) {
	posts := []domain.Post{}

	err := r.db.SelectContext(ctx, &posts, "SELECT * FROM post")
	if err != nil {
		return posts, fmt.Errorf("SQLitePostRepository.List: %w", err)
	}

	return posts, nil
}

func (r *PostRepository) Find(ctx context.Context, id uint) (domain.Post, error) {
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

func (r *PostRepository) Insert(ctx context.Context, post domain.Post) error {
	_, err := r.db.NamedExecContext(ctx, "INSERT INTO post (title, body) VALUES (:title, :body)", post)

	if err != nil {
		return fmt.Errorf("SQLitePostRepository.Insert: %w", err)
	}

	return nil
}

func (r *PostRepository) Delete(ctx context.Context, id uint) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM post WHERE id = $1", id)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("SQLitePostRepository.Delete: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete post rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}

	return nil
}

func (r *PostRepository) Update(ctx context.Context, post domain.PostUpdate) error {
	res, err := r.db.NamedExecContext(
		ctx,
		`UPDATE post
		SET
			title = IFNULL(:title, title),
			body = IFNULL(:body, body)
		WHERE id = :id`,
		post,
	)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update post rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}

	return nil
}
