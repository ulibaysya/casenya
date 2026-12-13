package syncservice

import (
	"context"
	"log/slog"

	"github.com/ulibaysya/casenya/internal/modules/item"
)

type Source interface {
	Items(ctx context.Context) ([]item.ExternalItem, error)
}

type Synchronizer interface {
	StartSync(ctx context.Context) (item.Synchronization, error)
}

type SyncService struct {
	logger *slog.Logger
	syncer Synchronizer
	src    Source
}

func New(logger *slog.Logger, syncer Synchronizer, src Source) *SyncService {
	return &SyncService{
		logger: logger,
		syncer: syncer,
		src:    src,
	}
}
