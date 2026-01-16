package opencollection

import (
	"go.etcd.io/bbolt"
	"github.com/spf13/afero"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
)

// Service implements OpenCollectionService
type Service struct {
	v1.UnimplementedOpenCollectionServiceServer
	db *bbolt.DB
	fs afero.Fs
}

// New creates a new opencollection service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db: db,
		fs: fs,
	}
}
