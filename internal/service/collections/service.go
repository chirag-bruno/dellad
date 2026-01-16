package collections

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	collectionsinternal "github.com/chirag-bruno/dellad/internal/collections"
	"github.com/chirag-bruno/dellad/internal/opencollection"
)

// Service implements CollectionsService
type Service struct {
	v1.UnimplementedCollectionsServiceServer
	db             *bbolt.DB
	fs             afero.Fs
	watcherManager *collectionsinternal.WatcherManager
}

// New creates a new collections service with dependencies
func New(db *bbolt.DB, fs afero.Fs) *Service {
	return &Service{
		db:             db,
		fs:             fs,
		watcherManager: collectionsinternal.NewWatcherManager(fs),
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

// MountCollection mounts a collection, watches for file changes, and streams progress events
func (s *Service) MountCollection(req *v1.MountCollectionRequest, stream v1.CollectionsService_MountCollectionServer) error {
	ctx := stream.Context()

	// Validate collection_id
	if req.CollectionId == "" {
		return status.Errorf(codes.InvalidArgument, "collection_id is required")
	}

	// Get collection from storage
	collection, err := collectionsinternal.GetCollection(s.db, req.CollectionId)
	if err != nil {
		return status.Errorf(codes.NotFound, "collection not found: %v", err)
	}

	// Verify path exists
	exists, err := afero.Exists(s.fs, collection.Path)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to check collection path: %v", err)
	}
	if !exists {
		return status.Errorf(codes.NotFound, "collection path does not exist: %s", collection.Path)
	}

	// Check if collection is already mounted
	cw, isNew, err := s.watcherManager.Add(req.CollectionId, collection.Path)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to create watcher: %v", err)
	}

	// If collection is already mounted, return error
	if !isNew {
		log.Printf("Collection %s is already mounted at %s", req.CollectionId, collection.Path)
		return status.Errorf(codes.AlreadyExists, "collection %s is already mounted", req.CollectionId)
	}

	log.Printf("Mounting collection %s at %s", req.CollectionId, collection.Path)

	// Start background goroutine for watcher events (silent updates)
	go s.handleWatcherEvents(ctx, cw, req.CollectionId, collection.Path)

	// Scan directory for request files
	requestFiles, err := s.scanRequestFiles(collection.Path)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to scan request files: %v", err)
	}

	// Process each file
	var totalFiles, cachedFiles, processedFiles int32
	for _, filePath := range requestFiles {
		// Get relative path from collection root
		relPath, err := filepath.Rel(collection.Path, filePath)
		if err != nil {
			relPath = filePath // Fallback to full path
		}

		// Check cache
		cached, err := collectionsinternal.GetItemMetadata(s.db, req.CollectionId, relPath)
		if err != nil {
			// Log error but continue
			continue
		}

		// Get file modification time
		fileInfo, err := s.fs.Stat(filePath)
		if err != nil {
			// Skip if file doesn't exist
			continue
		}
		mtime := fileInfo.ModTime()

		totalFiles++

		// Check if file changed or not cached
		if cached != nil && cached.MTime.Equal(mtime) {
			// File unchanged, stream cached status
			cachedFiles++
			log.Printf("[CACHE] Collection %s: Loaded %s from cache (type: %s, method: %s, url: %s)",
				req.CollectionId, relPath, cached.Type, cached.Method, cached.URL)
			if err := stream.Send(&v1.MountCollectionEvent{
				Event: &v1.MountCollectionEvent_Progress{
					Progress: &v1.MountProgress{
						FilePath:   relPath,
						ItemType:   cached.Type,
						Method:     cached.Method,
						Url:        cached.URL,
						PathParams: cached.PathParams,
						Cached:     true,
					},
				},
			}); err != nil {
				return err
			}
		} else {
			// File changed or not cached, parse and update
			log.Printf("[FILE] Collection %s: Reading and parsing %s", req.CollectionId, relPath)
			metadata, err := opencollection.ParseItemMetadata(s.fs, filePath)
			if err != nil {
				log.Printf("[ERROR] Collection %s: Failed to parse %s: %v", req.CollectionId, relPath, err)
				// Send error event but continue
				if err := stream.Send(&v1.MountCollectionEvent{
					Event: &v1.MountCollectionEvent_Error{
						Error: &v1.MountError{
							Message: err.Error(),
						},
					},
				}); err != nil {
					return err
				}
				continue
			}

			// Store in cache with collection ID and relative path
			cacheMetadata := &collectionsinternal.ItemMetadata{
				Path:         relPath,
				Type:         metadata.Type,
				Method:       metadata.Method,
				URL:          metadata.URL,
				PathParams:   metadata.PathParams,
				MTime:        metadata.MTime,
				CollectionID: req.CollectionId,
			}
			if err := collectionsinternal.StoreItemMetadata(s.db, cacheMetadata); err != nil {
				log.Printf("[ERROR] Collection %s: Failed to store metadata for %s: %v", req.CollectionId, relPath, err)
			} else {
				log.Printf("[FILE] Collection %s: Processed and cached %s (type: %s, method: %s, url: %s)",
					req.CollectionId, relPath, metadata.Type, metadata.Method, metadata.URL)
			}

			processedFiles++
			if err := stream.Send(&v1.MountCollectionEvent{
				Event: &v1.MountCollectionEvent_Progress{
					Progress: &v1.MountProgress{
						FilePath:   relPath,
						ItemType:   metadata.Type,
						Method:     metadata.Method,
						Url:        metadata.URL,
						PathParams: metadata.PathParams,
						Cached:     false,
					},
				},
			}); err != nil {
				return err
			}
		}
	}

	// Stream complete event
	log.Printf("Collection %s: Mount complete - Total: %d, Cached: %d, Processed: %d",
		req.CollectionId, totalFiles, cachedFiles, processedFiles)
	if err := stream.Send(&v1.MountCollectionEvent{
		Event: &v1.MountCollectionEvent_Complete{
			Complete: &v1.MountComplete{
				TotalFiles:     totalFiles,
				CachedFiles:    cachedFiles,
				ProcessedFiles: processedFiles,
			},
		},
	}); err != nil {
		return err
	}

	return nil
}

// GlobalSearch searches across all mounted collections by URL, name (file path), and method
// Uses a single search term that matches against any of these fields
func (s *Service) GlobalSearch(ctx context.Context, req *v1.GlobalSearchRequest) (*v1.GlobalSearchResponse, error) {
	// Validate search term
	if req.SearchTerm == "" {
		return &v1.GlobalSearchResponse{
			Items: []*v1.SearchResult{},
		}, nil
	}

	// Get all metadata from cache
	allMetadata, err := collectionsinternal.ListAllMetadata(s.db)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list metadata: %v", err)
	}

	// Normalize search term for case-insensitive matching
	searchTermLower := strings.ToLower(req.SearchTerm)

	// Filter results - match if search term appears in URL, path, or method
	var results []*v1.SearchResult
	for _, metadata := range allMetadata {
		// Check if search term matches in any field
		matchesURL := strings.Contains(strings.ToLower(metadata.URL), searchTermLower)
		matchesPath := strings.Contains(strings.ToLower(metadata.Path), searchTermLower)
		matchesMethod := strings.Contains(strings.ToLower(metadata.Method), searchTermLower)

		if matchesURL || matchesPath || matchesMethod {
			results = append(results, &v1.SearchResult{
				CollectionId: metadata.CollectionID,
				FilePath:     metadata.Path,
				ItemType:     metadata.Type,
				Method:       metadata.Method,
				Url:          metadata.URL,
				PathParams:   metadata.PathParams,
			})
		}
	}

	log.Printf("GlobalSearch: Found %d results for search term '%s'", len(results), req.SearchTerm)

	return &v1.GlobalSearchResponse{
		Items: results,
	}, nil
}

// scanRequestFiles scans a directory for request files, excluding .della
func (s *Service) scanRequestFiles(rootPath string) ([]string, error) {
	var requestFiles []string

	err := afero.Walk(s.fs, rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip .della directory
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return err
		}

		if relPath == ".della" || (len(relPath) > 7 && relPath[:7] == ".della/") {
			return nil
		}

		// Check if it's a request file
		if !info.IsDir() && opencollection.IsRequestFile(path) {
			requestFiles = append(requestFiles, path)
		}

		return nil
	})

	return requestFiles, err
}

// handleWatcherEvents handles file system events from the watcher (silent background updates)
func (s *Service) handleWatcherEvents(ctx context.Context, cw *collectionsinternal.CollectionWatcher, collectionID, collectionPath string) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-cw.Watcher.Events:
			if !ok {
				return
			}

			// Get relative path from collection root
			relPath, err := filepath.Rel(collectionPath, event.Name)
			if err != nil {
				relPath = event.Name // Fallback
			}

			// Skip .della directory
			if strings.HasPrefix(relPath, ".della") {
				continue
			}

			// Handle file events
			if event.Op&(fsnotify.Create|fsnotify.Write) != 0 {
				s.handleFileChange(collectionID, collectionPath, event.Name, relPath)
			} else if event.Op&fsnotify.Remove != 0 {
				s.handleFileDelete(collectionID, relPath)
			}

			// If it's a directory, add it to watcher
			if info, err := s.fs.Stat(event.Name); err == nil && info.IsDir() {
				if event.Op&fsnotify.Create != 0 {
					// New directory created, add to watcher
					cw.Watcher.Add(event.Name)
				}
			}
		case err, ok := <-cw.Watcher.Errors:
			if !ok {
				return
			}
			// Log error but continue watching
			_ = err
		}
	}
}

// handleFileChange handles file creation or modification (silent cache update)
func (s *Service) handleFileChange(collectionID, collectionPath, filePath, relPath string) {
	// Check if it's a request file
	if !opencollection.IsRequestFile(filePath) {
		return
	}

	// Parse metadata
	log.Printf("[WATCHER] Collection %s: Detected change in %s, updating cache", collectionID, relPath)
	metadata, err := opencollection.ParseItemMetadata(s.fs, filePath)
	if err != nil {
		log.Printf("[WATCHER ERROR] Collection %s: Failed to parse %s: %v", collectionID, relPath, err)
		return
	}

	// Store in cache
	cacheMetadata := &collectionsinternal.ItemMetadata{
		Path:         relPath,
		Type:         metadata.Type,
		Method:       metadata.Method,
		URL:          metadata.URL,
		PathParams:   metadata.PathParams,
		MTime:        metadata.MTime,
		CollectionID: collectionID,
	}
	if err := collectionsinternal.StoreItemMetadata(s.db, cacheMetadata); err != nil {
		log.Printf("[WATCHER ERROR] Collection %s: Failed to store metadata for %s: %v", collectionID, relPath, err)
	} else {
		log.Printf("[WATCHER] Collection %s: Updated cache for %s (type: %s, method: %s, url: %s)",
			collectionID, relPath, metadata.Type, metadata.Method, metadata.URL)
	}
}

// handleFileDelete handles file deletion (silent cache removal)
func (s *Service) handleFileDelete(collectionID, relPath string) {
	log.Printf("[WATCHER] Collection %s: Detected deletion of %s, removing from cache", collectionID, relPath)
	if err := collectionsinternal.DeleteItemMetadata(s.db, collectionID, relPath); err != nil {
		log.Printf("[WATCHER ERROR] Collection %s: Failed to delete metadata for %s: %v", collectionID, relPath, err)
	} else {
		log.Printf("[WATCHER] Collection %s: Removed %s from cache", collectionID, relPath)
	}
}
