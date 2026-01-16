package collections

import (
	"context"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	collectionsinternal "github.com/chirag-bruno/dellad/internal/collections"
)

// Service implements CollectionsService
type Service struct {
	v1.UnimplementedCollectionsServiceServer
	db *bbolt.DB
	fs afero.Fs
}

// New creates a new collections service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db: db,
		fs: fs,
	}
}

// ListCollections returns all registered collections
func (s *Service) ListCollections(ctx context.Context, req *v1.ListCollectionsRequest) (*v1.ListCollectionsResponse, error) {
	// Retrieve all collections from the database
	records, err := collectionsinternal.ListAllCollections(s.db)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list collections: %v", err)
	}

	// Convert records to proto messages
	collections := make([]*v1.CollectionInfo, 0, len(records))
	for _, record := range records {
		collections = append(collections, &v1.CollectionInfo{
			Id:      record.ID,
			Path:    record.Path,
			Name:    record.Name,
			Version: record.Version,
			Summary: record.Summary,
			Bundled: record.Bundled,
		})
	}

	return &v1.ListCollectionsResponse{
		Collections: collections,
	}, nil
}
