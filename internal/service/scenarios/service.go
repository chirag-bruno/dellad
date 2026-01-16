package scenarios

import (
	"go.etcd.io/bbolt"
	"github.com/spf13/afero"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
)

// Service implements ScenariosService
type Service struct {
	v1.UnimplementedScenariosServiceServer
	db *bbolt.DB
	fs afero.Fs
}

// New creates a new scenarios service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db: db,
		fs: fs,
	}
}
