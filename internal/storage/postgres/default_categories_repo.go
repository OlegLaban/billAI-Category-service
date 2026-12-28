package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

type DefaultCategoriesRepo struct {
	db *sql.DB
}

func NewDefaultCategoriesRepo(db *sql.DB) *DefaultCategoriesRepo {
	return &DefaultCategoriesRepo{db: db}
}

func (dcr *DefaultCategoriesRepo) CheckDefaultCategoryName(ctx context.Context, category string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM default_categories
	WHERE category_name = $1)`
	err := dcr.db.QueryRowContext(ctx, query, category).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check category: %w", err)
	}
	return exists, nil
}

func (dcr *DefaultCategoriesRepo) AddDefaultCategoryWithUsers(ctx context.Context, category string) error {
	query := `INSERT INTO default_categories (category_name) 
	VALUES($1)
	ON CONFLICT (category_name) DO NOTHING`
	tx, err := dcr.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault})
	if err != nil {
		return fmt.Errorf("failed to begin transaction in AddDefaultCategoryWithUsers: %w", err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, query, category)
	if err != nil {
		return fmt.Errorf("failed to add category in default_categories table: %w", err)
	}
	query = `INSERT INTO user_categories (user_id, category_name, is_default)
	SELECT DISTINCT user_id, $1, true
	FROM user_categories`
	_, err = tx.ExecContext(ctx, query, category)
	if err != nil {
		return fmt.Errorf("failed to add category in user_categories table: %w", err)
	}
	return tx.Commit()
}
