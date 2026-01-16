package opencollection

import (
	"context"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	ocinternal "github.com/chirag-bruno/dellad/internal/opencollection"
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

// LinkCollection validates and registers an opencollection directory
func (s *Service) LinkCollection(ctx context.Context, req *v1.LinkCollectionRequest) (*v1.LinkCollectionResponse, error) {
	if req.Path == "" {
		return nil, status.Errorf(codes.InvalidArgument, "path is required")
	}

	// Normalize and validate the path
	normalizedPath, err := ocinternal.NormalizePath(req.Path)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to normalize path: %v", err)
	}

	// Validate that the path is a directory
	if err := ocinternal.ValidateDirectory(s.fs, normalizedPath); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid directory: %v", err)
	}

	// Find the opencollection file
	collectionFile, err := ocinternal.FindOpenCollectionFile(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to find opencollection file: %v", err)
	}

	// Parse the collection file
	collection, err := ocinternal.ParseCollectionFile(s.fs, collectionFile)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to parse collection file: %v", err)
	}

	// Generate stable ID from normalized path
	stableID := ocinternal.GenerateStableID(normalizedPath)

	// Check if .della directory already exists
	dellaExists, err := ocinternal.DellaExists(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check .della directory: %v", err)
	}

	// Prepare metadata with collection information
	metadata := &ocinternal.DellaMetadata{
		ID:      stableID,
		Name:    collection.Info.Name,
		Version: collection.Info.Version,
		Summary: collection.Info.Summary,
	}

	var existingMetadata *ocinternal.DellaMetadata
	if dellaExists {
		// Parse existing della.yml to get metadata
		existingMetadata, err = ocinternal.ReadDellaMetadata(s.fs, normalizedPath)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to read della.yml: %v", err)
		}
		// If metadata exists, update it with current collection info
		if existingMetadata != nil {
			// Update metadata with current collection information
			metadata.ID = stableID // Always use current stable ID
			metadata.Name = collection.Info.Name
			metadata.Version = collection.Info.Version
			metadata.Summary = collection.Info.Summary
			// Write updated metadata
			if err := ocinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return nil, status.Errorf(codes.Internal, "failed to update della.yml: %v", err)
			}
		} else {
			// .della exists but no valid metadata, create it
			if err := ocinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return nil, status.Errorf(codes.Internal, "failed to create della.yml: %v", err)
			}
		}
	} else {
		// .della doesn't exist, create it with metadata
		if err := ocinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to create .della directory and della.yml: %v", err)
		}
	}

	// Create collection record
	record := ocinternal.CollectionRecord{
		ID:      stableID,
		Path:    normalizedPath,
		Name:    collection.Info.Name,
		Version: collection.Info.Version,
		Summary: collection.Info.Summary,
		Bundled: collection.Bundled,
	}

	// Store in database (this will update if it already exists)
	if err := ocinternal.StoreCollection(s.db, record); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to store collection: %v", err)
	}

	// Return response
	return &v1.LinkCollectionResponse{
		Id:      record.ID,
		Path:    record.Path,
		Name:    record.Name,
		Version: record.Version,
		Summary: record.Summary,
		Bundled: record.Bundled,
	}, nil
}
