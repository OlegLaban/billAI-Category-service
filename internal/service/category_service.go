package service

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	internalerrors "github.com/OlegLaban/billAI-Category-service/internal/internal_errors"
	"github.com/OlegLaban/billAI-Category-service/internal/models"
	"github.com/google/uuid"
)

type UserCategoriesRepository interface {
	GetUserCategories(ctx context.Context, userID uuid.UUID) ([]models.Category, error)
	AddUserDefaultCategories(ctx context.Context, userID uuid.UUID) error
}

type DefaultCategoriesRepository interface {
	CheckDefaultCategoryName(ctx context.Context, category string) (bool, error)
	AddDefaultCategoryWithUsers(ctx context.Context, category string) error
}

type CategoryService struct {
	UserCategoriesRepo    UserCategoriesRepository
	DefaultCategoriesRepo DefaultCategoriesRepository
}

func NewCategoryService(ucr UserCategoriesRepository, dcr DefaultCategoriesRepository) *CategoryService {
	return &CategoryService{UserCategoriesRepo: ucr, DefaultCategoriesRepo: dcr}
}

func (cs *CategoryService) GetUserCategories(ctx context.Context, userID uuid.UUID) ([]models.Category, error) {
	if userID == uuid.Nil {
		return nil, internalerrors.ErrorUserNotFound
	}
	categories, err := cs.UserCategoriesRepo.GetUserCategories(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get all categories: %w", err)
	}
	if categories == nil {
		return nil, internalerrors.ErrorUserNotFound
	}
	return categories, nil
}

func (cs *CategoryService) AddDefaultCategory(ctx context.Context, category string) error {
	arr := strings.Fields(category)
	category = strings.Join(arr, " ")
	runes := []rune(category)
	runes[0] = unicode.ToUpper(runes[0])
	category = string(runes)
	exists, err := cs.DefaultCategoriesRepo.CheckDefaultCategoryName(ctx, category)
	if err != nil {
		return fmt.Errorf("failed in default categories: %w", err)
	}
	if !exists {
		if err := cs.DefaultCategoriesRepo.AddDefaultCategoryWithUsers(ctx, category); err != nil {
			return fmt.Errorf("failed in default categories: %w", err)
		}
		return nil
	}
	return internalerrors.ErrorCategoryExist
}

func (cs *CategoryService) HandleUserCreated(ctx context.Context, userID uuid.UUID) error {
	return cs.UserCategoriesRepo.AddUserDefaultCategories(ctx, userID)
}
