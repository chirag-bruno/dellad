package events

import (
	"go.etcd.io/bbolt"
	"github.com/spf13/afero"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
)

// Service implements EventsService
type Service struct {
	v1.UnimplementedEventsServiceServer
	db *bbolt.DB
	fs afero.Fs
}

// New creates a new events service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db: db,
		fs: fs,
	}
}
