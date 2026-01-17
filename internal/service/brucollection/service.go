package brucollection

import (
	"context"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	bruinternal "github.com/chirag-bruno/dellad/internal/brucollection"
)

// Service implements BruCollectionService
type Service struct {
	v1.UnimplementedBruCollectionServiceServer
	db *bbolt.DB
	fs afero.Fs
}

// New creates a new brucollection service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db: db,
		fs: fs,
	}
}

// LinkCollection validates and registers a Bruno collection directory
func (s *Service) LinkCollection(ctx context.Context, req *v1.BruLinkCollectionRequest) (*v1.BruLinkCollectionResponse, error) {
	if req.Path == "" {
		return nil, status.Errorf(codes.InvalidArgument, "path is required")
	}

	// Normalize and validate the path
	normalizedPath, err := bruinternal.NormalizePath(req.Path)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to normalize path: %v", err)
	}

	// Validate that the path is a directory
	if err := bruinternal.ValidateDirectory(s.fs, normalizedPath); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid directory: %v", err)
	}

	// Find the bruno.json file
	brunoJsonFile, err := bruinternal.FindBrunoJsonFile(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to find bruno.json file: %v", err)
	}

	// Parse the bruno.json file
	brunoJson, err := bruinternal.ParseBrunoJson(s.fs, brunoJsonFile)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to parse bruno.json file: %v", err)
	}

	// Generate stable ID from normalized path
	stableID := bruinternal.GenerateStableID(normalizedPath)

	// Check if .della directory already exists
	dellaExists, err := bruinternal.DellaExists(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to check .della directory: %v", err)
	}

	// Prepare metadata with collection information
	metadata := &bruinternal.DellaMetadata{
		ID:      stableID,
		Name:    brunoJson.Name,
		Version: brunoJson.Version,
	}

	if dellaExists {
		// Parse existing della.yml to get metadata
		existingMetadata, err := bruinternal.ReadDellaMetadata(s.fs, normalizedPath)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to read della.yml: %v", err)
		}
		// If metadata exists, update it with current collection info
		if existingMetadata != nil {
			// Update metadata with current collection information
			metadata.ID = stableID // Always use current stable ID
			metadata.Name = brunoJson.Name
			metadata.Version = brunoJson.Version
			// Write updated metadata
			if err := bruinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return nil, status.Errorf(codes.Internal, "failed to update della.yml: %v", err)
			}
		} else {
			// .della exists but no valid metadata, create it
			if err := bruinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return nil, status.Errorf(codes.Internal, "failed to create della.yml: %v", err)
			}
		}
	} else {
		// .della doesn't exist, create it with metadata
		if err := bruinternal.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
			return nil, status.Errorf(codes.Internal, "failed to create .della directory and della.yml: %v", err)
		}
	}

	// Create collection record
	record := bruinternal.CollectionRecord{
		ID:      stableID,
		Path:    normalizedPath,
		Name:    brunoJson.Name,
		Version: brunoJson.Version,
	}

	// Store in database (this will update if it already exists)
	if err := bruinternal.StoreCollection(s.db, record); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to store collection: %v", err)
	}

	// Return response
	return &v1.BruLinkCollectionResponse{
		Id:      record.ID,
		Path:    record.Path,
		Name:    record.Name,
		Version: record.Version,
	}, nil
}
