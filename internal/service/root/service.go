package root

import (
	"context"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
)

// Service implements RootService
type Service struct {
	v1.UnimplementedRootServiceServer
	db      *bbolt.DB
	fs      afero.Fs
	version string
}

// New creates a new root service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db:      db,
		fs:      fs,
		version: "0.1.0", // TODO: Set from build flags
	}
}

// GetVersion returns the version string
func (s *Service) GetVersion(ctx context.Context, req *v1.GetVersionRequest) (*v1.GetVersionResponse, error) {
	return &v1.GetVersionResponse{
		Version: s.version,
	}, nil
}

// Health returns the health status
func (s *Service) Health(ctx context.Context, req *v1.HealthRequest) (*v1.HealthResponse, error) {
	return Health(s.db, s.fs, ctx, req)
}

// Health is a pure function that returns the health status
func Health(db *bbolt.DB, fs afero.Fs, ctx context.Context, req *v1.HealthRequest) (*v1.HealthResponse, error) {
	return &v1.HealthResponse{
		Healthy: true,
	}, nil
}
