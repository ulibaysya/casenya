package item

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrSyncAlreadyStarted = errors.New("sync already started")
)
