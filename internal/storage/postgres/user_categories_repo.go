package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/OlegLaban/billAI-Category-service/internal/models"
	"github.com/google/uuid"
)

type UserCategoriesRepo struct {
	db *sql.DB
}

func NewUserCategoriesRepo(db *sql.DB) *UserCategoriesRepo {
	return &UserCategoriesRepo{db: db}
}

func (ucr *UserCategoriesRepo) GetUserCategories(ctx context.Context, userID uuid.UUID) ([]models.Category, error) {
	query := `SELECT id, user_id, category_name, is_default FROM user_categories
	WHERE user_id = $1`
	rows, err := ucr.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()
	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		err := rows.Scan(&cat.Id, &cat.UserID, &cat.Name, &cat.IsDefault)
		if err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		categories = append(categories, cat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iteration failed: %w", err)
	}
	return categories, nil
}

func (ucr *UserCategoriesRepo) AddUserDefaultCategories(ctx context.Context, userID uuid.UUID) error {
	query := `INSERT INTO user_categories (user_id, category_name, is_default)
	SELECT $1, category_name, true
	FROM default_categories`
	tx, err := ucr.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault})
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to add user default categories: %w", err)
	}
	return tx.Commit()
}
