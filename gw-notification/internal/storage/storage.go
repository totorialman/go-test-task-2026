package storage

import (
	"context"

	"github.com/totorialman/go-test-task-2026/gw-notification/pkg/models"
)

type Repository interface {
	SaveNotification(ctx context.Context, notification *models.LargeTransferNotification) error
	GetNotificationByID(ctx context.Context, id string) (*models.LargeTransferNotification, error)
	GetNotificationsByUserID(ctx context.Context, userID string, limit, offset int64) ([]*models.LargeTransferNotification, error)
	Close() error
}