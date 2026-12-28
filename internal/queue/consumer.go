package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"

	internalerrors "github.com/OlegLaban/billAI-Category-service/internal/internal_errors"
	"github.com/OlegLaban/billAI-Category-service/internal/models"
	"github.com/google/uuid"
)

type Store interface {
	Dequeue(ctx context.Context) ([]byte, error)
	SaveResult(ctx context.Context, id string, payload []byte) error
}

type Categories interface {
	GetUserCategories(ctx context.Context, userID uuid.UUID) ([]models.Category, error)
}

type Request struct {
	ID     string `json:"id"`
	Action string `json:"action"`
	UserID string `json:"user_id"`
}

type Consumer struct {
	store      Store
	categories Categories
}

func NewConsumer(store Store, categories Categories) *Consumer {
	return &Consumer{store: store, categories: categories}
}

func (c *Consumer) Run(ctx context.Context) error {
	log.Println("category queue consumer started")
	for {
		raw, err := c.store.Dequeue(ctx)
		if err != nil {
			return err
		}
		c.handle(ctx, raw)
	}
}

func (c *Consumer) handle(ctx context.Context, raw []byte) {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		log.Printf("bad category queue message: %v", err)
		return
	}
	if req.ID == "" {
		return
	}
	if err := c.store.SaveResult(ctx, req.ID, c.dispatch(ctx, req)); err != nil {
		log.Printf("save category result %s: %v", req.ID, err)
	}
}

func (c *Consumer) dispatch(ctx context.Context, req Request) []byte {
	if req.Action != "categories" {
		return marshalResult(req.ID, "error", "unknown action", nil)
	}
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return marshalResult(req.ID, "error", "Invalid user ID format in header", nil)
	}
	categories, err := c.categories.GetUserCategories(ctx, userID)
	if err != nil {
		if errors.Is(err, internalerrors.ErrorUserNotFound) {
			return marshalResult(req.ID, "error", "User not found", nil)
		}
		log.Printf("load categories failed: %v", err)
		return marshalResult(req.ID, "error", "Server error", nil)
	}
	return marshalResult(req.ID, "done", "", map[string]any{"categories": categories})
}

func marshalResult(id, status, errText string, body any) []byte {
	out := struct {
		ID     string          `json:"id"`
		Status string          `json:"status"`
		Body   json.RawMessage `json:"body,omitempty"`
		Error  string          `json:"error,omitempty"`
	}{ID: id, Status: status, Error: errText}
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			out.Status = "error"
			out.Error = "failed to encode response"
		} else {
			out.Body = raw
		}
	}
	payload, _ := json.Marshal(out)
	return payload
}
