package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/ulibaysya/casenya/internal/modules/item"
)

type Storage interface {
	// You shouldn't do anything with unlock func after Unlock returns nil
	// error.
	LockItemsSynchronization(ctx context.Context) (item.SynchronizationLock, error)

	// Peforms search by ID, then by Name by Hash().
	FindExternalItem(ctx context.Context, extItem item.ExternalItem) (item.ExternalItemRef, error)
	CreateExternalItem(ctx context.Context, date time.Time, extItem item.ExternalItem) (int64, error)
	// Leave externalID empty so as not update external ID
	UpdateExteralItemSyncData(ctx context.Context, date time.Time, itemID int64, externalID string) error
	// Leave extItem.ID empty so as not update external ID
	UpdateExteralItemEntirely(ctx context.Context, date time.Time, itemID int64, extItem item.ExternalItem) error
}

type Source interface {
	Items(ctx context.Context) ([]item.ExternalItem, error)
}

type Service struct {
	logger *slog.Logger
	strg   Storage
	src    Source
}

func New(logger *slog.Logger, strg Storage, src Source) *Service {
	return &Service{
		logger: logger,
		strg:   strg,
		src:    src,
	}
}
