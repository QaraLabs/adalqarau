package export

import "errors"

var (
	ErrUnloadNotFound = errors.New("unload not found")
	ErrNoPendingWork  = errors.New("no pending unload work")
)
