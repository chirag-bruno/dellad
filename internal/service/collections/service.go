package collections

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	"github.com/chirag-bruno/dellad/internal/brucollection"
	collectionsinternal "github.com/chirag-bruno/dellad/internal/collections"
	"github.com/chirag-bruno/dellad/internal/opencollection"
)

// parseJob represents a file to be parsed by a worker
type parseJob struct {
	filePath string
	relPath  string
	mtime    time.Time
}

// parseResult holds the result of parsing a single file
type parseResult struct {
	job      parseJob
	cached   bool
	metadata *collectionsinternal.ItemMetadata
	progress *v1.MountProgress
	err      error
}

// batchCacheWriter collects metadata items and writes them in batches
type batchCacheWriter struct {
	db        *bbolt.DB
	items     []*collectionsinternal.ItemMetadata
	batchSize int
	mu        sync.Mutex
	wg        sync.WaitGroup
	itemsChan chan *collectionsinternal.ItemMetadata
	done      chan struct{}
}

// newBatchCacheWriter creates a new batch cache writer
func newBatchCacheWriter(db *bbolt.DB, batchSize int) *batchCacheWriter {
	bcw := &batchCacheWriter{
		db:        db,
		items:     make([]*collectionsinternal.ItemMetadata, 0, batchSize),
		batchSize: batchSize,
		itemsChan: make(chan *collectionsinternal.ItemMetadata, batchSize*2),
		done:      make(chan struct{}),
	}
	bcw.wg.Add(1)
	go bcw.run()
	return bcw
}

// run processes items from the channel and batches writes
func (bcw *batchCacheWriter) run() {
	defer bcw.wg.Done()

	ticker := time.NewTicker(100 * time.Millisecond) // Flush every 100ms if not full
	defer ticker.Stop()

	for {
		select {
		case item, ok := <-bcw.itemsChan:
			if !ok {
				// Channel closed, flush remaining items
				bcw.flush()
				return
			}
			bcw.mu.Lock()
			bcw.items = append(bcw.items, item)
			shouldFlush := len(bcw.items) >= bcw.batchSize
			bcw.mu.Unlock()

			if shouldFlush {
				bcw.flush()
			}
		case <-ticker.C:
			bcw.flush()
		case <-bcw.done:
			// Drain remaining items from channel
			for item := range bcw.itemsChan {
				bcw.mu.Lock()
				bcw.items = append(bcw.items, item)
				bcw.mu.Unlock()
			}
			bcw.flush()
			return
		}
	}
}

// Add queues an item to be written
func (bcw *batchCacheWriter) Add(item *collectionsinternal.ItemMetadata) {
	bcw.itemsChan <- item
}

// flush writes all pending items to the database
func (bcw *batchCacheWriter) flush() {
	bcw.mu.Lock()
	if len(bcw.items) == 0 {
		bcw.mu.Unlock()
		return
	}
	itemsToWrite := bcw.items
	bcw.items = make([]*collectionsinternal.ItemMetadata, 0, bcw.batchSize)
	bcw.mu.Unlock()

	if err := collectionsinternal.StoreItemMetadataBatch(bcw.db, itemsToWrite); err != nil {
		log.Printf("[CACHE ERROR] Failed to batch write %d items: %v", len(itemsToWrite), err)
	} else {
		log.Printf("[CACHE] Batch wrote %d items", len(itemsToWrite))
	}
}

// Close stops the batch writer and flushes remaining items
func (bcw *batchCacheWriter) Close() {
	close(bcw.itemsChan)
	bcw.wg.Wait()
}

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

// LinkCollection validates and registers a collection directory
// It auto-detects whether the collection is OpenCollection (opencollection.yml) or Bruno (bruno.json)
func (s *Service) LinkCollection(ctx context.Context, req *v1.LinkCollectionRequest) (*v1.LinkCollectionResponse, error) {
	if req.Path == "" {
		return nil, status.Errorf(codes.InvalidArgument, "path is required")
	}

	// Normalize the path
	normalizedPath, err := normalizePath(req.Path)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to normalize path: %v", err)
	}

	// Validate that the path is a directory
	if err := validateDirectory(s.fs, normalizedPath); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid directory: %v", err)
	}

	// Detect collection type
	collectionType, err := collectionsinternal.DetectCollectionType(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to detect collection type: %v", err)
	}

	// Delegate to appropriate loader based on type
	switch collectionType {
	case collectionsinternal.CollectionTypeOpen:
		return s.linkOpenCollection(ctx, normalizedPath)
	case collectionsinternal.CollectionTypeBru:
		return s.linkBruCollection(ctx, normalizedPath)
	default:
		return nil, status.Errorf(codes.Internal, "unknown collection type: %s", collectionType)
	}
}

// linkOpenCollection handles linking an OpenCollection
func (s *Service) linkOpenCollection(ctx context.Context, normalizedPath string) (*v1.LinkCollectionResponse, error) {
	// Find the opencollection file
	collectionFile, err := opencollection.FindOpenCollectionFile(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to find opencollection file: %v", err)
	}

	// Parse the collection file
	collection, err := opencollection.ParseCollectionFile(s.fs, collectionFile)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to parse collection file: %v", err)
	}

	// Generate stable ID from normalized path
	stableID := opencollection.GenerateStableID(normalizedPath)

	// Handle .della directory and metadata
	if err := s.handleDellaMetadata(normalizedPath, stableID, collection.Info.Name, collection.Info.Version, collection.Info.Summary); err != nil {
		return nil, err
	}

	// Create and store collection record
	record := collectionsinternal.CollectionRecord{
		ID:      stableID,
		Path:    normalizedPath,
		Name:    collection.Info.Name,
		Version: collection.Info.Version,
		Summary: collection.Info.Summary,
		Bundled: collection.Bundled,
		Type:    collectionsinternal.CollectionTypeOpen,
	}

	if err := collectionsinternal.StoreCollection(s.db, record); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to store collection: %v", err)
	}

	return &v1.LinkCollectionResponse{
		Id:             record.ID,
		Path:           record.Path,
		Name:           record.Name,
		Version:        record.Version,
		Summary:        record.Summary,
		Bundled:        record.Bundled,
		CollectionType: string(record.Type),
	}, nil
}

// linkBruCollection handles linking a Bruno collection
func (s *Service) linkBruCollection(ctx context.Context, normalizedPath string) (*v1.LinkCollectionResponse, error) {
	// Find the bruno.json file
	brunoJsonFile, err := brucollection.FindBrunoJsonFile(s.fs, normalizedPath)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "failed to find bruno.json file: %v", err)
	}

	// Parse the bruno.json file
	brunoJson, err := brucollection.ParseBrunoJson(s.fs, brunoJsonFile)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to parse bruno.json file: %v", err)
	}

	// Generate stable ID from normalized path
	stableID := brucollection.GenerateStableID(normalizedPath)

	// Handle .della directory and metadata
	if err := s.handleDellaMetadata(normalizedPath, stableID, brunoJson.Name, brunoJson.Version, ""); err != nil {
		return nil, err
	}

	// Create and store collection record
	record := collectionsinternal.CollectionRecord{
		ID:      stableID,
		Path:    normalizedPath,
		Name:    brunoJson.Name,
		Version: brunoJson.Version,
		Summary: "",
		Bundled: false,
		Type:    collectionsinternal.CollectionTypeBru,
	}

	if err := collectionsinternal.StoreCollection(s.db, record); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to store collection: %v", err)
	}

	return &v1.LinkCollectionResponse{
		Id:             record.ID,
		Path:           record.Path,
		Name:           record.Name,
		Version:        record.Version,
		Summary:        record.Summary,
		Bundled:        record.Bundled,
		CollectionType: string(record.Type),
	}, nil
}

// handleDellaMetadata manages the .della directory and della.yml metadata
func (s *Service) handleDellaMetadata(normalizedPath, stableID, name, version, summary string) error {
	dellaExists, err := opencollection.DellaExists(s.fs, normalizedPath)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to check .della directory: %v", err)
	}

	metadata := &opencollection.DellaMetadata{
		ID:      stableID,
		Name:    name,
		Version: version,
		Summary: summary,
	}

	if dellaExists {
		existingMetadata, err := opencollection.ReadDellaMetadata(s.fs, normalizedPath)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to read della.yml: %v", err)
		}
		if existingMetadata != nil {
			// Update with current values
			if err := opencollection.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return status.Errorf(codes.Internal, "failed to update della.yml: %v", err)
			}
		} else {
			if err := opencollection.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
				return status.Errorf(codes.Internal, "failed to create della.yml: %v", err)
			}
		}
	} else {
		if err := opencollection.WriteDellaMetadata(s.fs, normalizedPath, metadata); err != nil {
			return status.Errorf(codes.Internal, "failed to create .della directory and della.yml: %v", err)
		}
	}

	return nil
}

// normalizePath resolves the path to an absolute, cleaned path
func normalizePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(absPath), nil
}

// validateDirectory checks if the path exists and is a directory
func validateDirectory(fs afero.Fs, path string) error {
	info, err := fs.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return err
		}
		return err
	}
	if !info.IsDir() {
		return os.ErrInvalid
	}
	return nil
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
			Id:             record.ID,
			Path:           record.Path,
			Name:           record.Name,
			Version:        record.Version,
			Summary:        record.Summary,
			Bundled:        record.Bundled,
			CollectionType: string(record.Type),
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

	log.Printf("Mounting collection %s (type: %s) at %s", req.CollectionId, collection.Type, collection.Path)

	// Start background goroutine for watcher events (silent updates)
	go s.handleWatcherEvents(ctx, cw, req.CollectionId, collection.Path, collection.Type)

	// Scan directory for all parsable files based on collection type
	parsableFiles, err := s.scanParsableFiles(collection.Path, collection.Type)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to scan parsable files: %v", err)
	}

	// Use concurrent worker pool for file parsing
	totalFiles, cachedFiles, processedFiles, err := s.mountWithWorkerPool(
		ctx, stream, req.CollectionId, collection.Path, collection.Type, parsableFiles,
	)
	if err != nil {
		return err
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

// mountWithWorkerPool processes files concurrently using a worker pool
func (s *Service) mountWithWorkerPool(
	ctx context.Context,
	stream v1.CollectionsService_MountCollectionServer,
	collectionID string,
	collectionPath string,
	collectionType collectionsinternal.CollectionType,
	parsableFiles []string,
) (totalFiles, cachedFiles, processedFiles int32, err error) {
	// Determine number of workers based on CPU cores
	numWorkers := runtime.GOMAXPROCS(0)
	if numWorkers > 8 {
		numWorkers = 8 // Cap to avoid too much contention
	}
	if numWorkers < 2 {
		numWorkers = 2 // Minimum 2 workers
	}

	log.Printf("[WORKERS] Starting %d parse workers for collection %s", numWorkers, collectionID)

	// Create channels
	jobs := make(chan parseJob, len(parsableFiles))
	results := make(chan parseResult, len(parsableFiles))

	// Create batch cache writer (batch size of 50 items)
	cacheWriter := newBatchCacheWriter(s.db, 50)

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			s.parseWorker(ctx, workerID, jobs, results, collectionID, collectionPath, collectionType)
		}(i)
	}

	// Send jobs in a goroutine
	go func() {
		for _, filePath := range parsableFiles {
			relPath, relErr := filepath.Rel(collectionPath, filePath)
			if relErr != nil {
				relPath = filePath // Fallback to full path
			}

			// Get file modification time
			fileInfo, statErr := s.fs.Stat(filePath)
			if statErr != nil {
				// Skip if file doesn't exist
				continue
			}

			jobs <- parseJob{
				filePath: filePath,
				relPath:  relPath,
				mtime:    fileInfo.ModTime(),
			}
		}
		close(jobs)
	}()

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results and stream (must be sequential for gRPC stream)
	for result := range results {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			cacheWriter.Close()
			return totalFiles, cachedFiles, processedFiles, ctx.Err()
		default:
		}

		if result.err != nil {
			log.Printf("[ERROR] Collection %s: Failed to parse %s: %v", collectionID, result.job.relPath, result.err)
			if streamErr := stream.Send(&v1.MountCollectionEvent{
				Event: &v1.MountCollectionEvent_Error{
					Error: &v1.MountError{
						Message: result.err.Error(),
					},
				},
			}); streamErr != nil {
				cacheWriter.Close()
				return totalFiles, cachedFiles, processedFiles, streamErr
			}
			continue
		}

		totalFiles++

		if result.cached {
			cachedFiles++
			log.Printf("[CACHE] Collection %s: Loaded %s from cache", collectionID, result.job.relPath)
		} else {
			processedFiles++
			// Queue for batch cache write (non-blocking)
			cacheWriter.Add(result.metadata)
			log.Printf("[FILE] Collection %s: Processed %s (category: %s, type: %s, method: %s, url: %s, name: %s)",
				collectionID, result.job.relPath, result.metadata.FileCategory, result.metadata.Type,
				result.metadata.Method, result.metadata.URL, result.metadata.Name)
		}

		// Stream progress
		if streamErr := stream.Send(&v1.MountCollectionEvent{
			Event: &v1.MountCollectionEvent_Progress{
				Progress: result.progress,
			},
		}); streamErr != nil {
			cacheWriter.Close()
			return totalFiles, cachedFiles, processedFiles, streamErr
		}
	}

	// Close cache writer and wait for final flush
	cacheWriter.Close()

	return totalFiles, cachedFiles, processedFiles, nil
}

// parseWorker is a worker goroutine that processes parse jobs
func (s *Service) parseWorker(
	ctx context.Context,
	workerID int,
	jobs <-chan parseJob,
	results chan<- parseResult,
	collectionID string,
	collectionPath string,
	collectionType collectionsinternal.CollectionType,
) {
	for job := range jobs {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			return
		default:
		}

		result := parseResult{job: job}

		// Check cache first (BoltDB reads are concurrent)
		cached, cacheErr := collectionsinternal.GetItemMetadata(s.db, collectionID, job.relPath)
		if cacheErr != nil {
			// Log but don't fail - treat as cache miss
			log.Printf("[WORKER %d] Cache read error for %s: %v", workerID, job.relPath, cacheErr)
		}

		// Check if file unchanged and cached
		if cached != nil && cached.MTime.Equal(job.mtime) {
			result.cached = true
			result.progress = &v1.MountProgress{
				FilePath:     job.relPath,
				FileCategory: string(cached.FileCategory),
				ItemType:     cached.Type,
				Method:       cached.Method,
				Url:          cached.URL,
				PathParams:   cached.PathParams,
				Cached:       true,
			}
			results <- result
			continue
		}

		// Parse file based on collection type
		var fileCategory collectionsinternal.FileCategory
		var itemType, method, url, name string
		var pathParams []string
		var seq int
		var parseMtime = job.mtime

		switch collectionType {
		case collectionsinternal.CollectionTypeOpen:
			metadata, parseErr := opencollection.ParseItemMetadata(s.fs, job.filePath)
			if parseErr != nil {
				result.err = parseErr
				results <- result
				continue
			}
			fileCategory = collectionsinternal.FileCategory(metadata.FileCategory)
			itemType = metadata.Type
			method = metadata.Method
			url = metadata.URL
			pathParams = metadata.PathParams
			name = metadata.Name
			seq = metadata.Seq
			parseMtime = metadata.MTime

		case collectionsinternal.CollectionTypeBru:
			metadata, parseErr := brucollection.ParseItemMetadata(s.fs, job.filePath)
			if parseErr != nil {
				result.err = parseErr
				results <- result
				continue
			}
			fileCategory = collectionsinternal.FileCategory(metadata.FileCategory)
			itemType = metadata.Type
			method = metadata.Method
			url = metadata.URL
			pathParams = metadata.PathParams
			name = metadata.Name
			seq = metadata.Seq
			parseMtime = metadata.MTime

		default:
			result.err = status.Errorf(codes.Internal, "unknown collection type: %s", collectionType)
			results <- result
			continue
		}

		// Prepare metadata for cache storage
		result.metadata = &collectionsinternal.ItemMetadata{
			Path:         job.relPath,
			FileCategory: fileCategory,
			Type:         itemType,
			Method:       method,
			URL:          url,
			PathParams:   pathParams,
			Name:         name,
			Seq:          seq,
			MTime:        parseMtime,
			CollectionID: collectionID,
		}

		// Prepare progress for streaming
		result.progress = &v1.MountProgress{
			FilePath:     job.relPath,
			FileCategory: string(fileCategory),
			ItemType:     itemType,
			Method:       method,
			Url:          url,
			PathParams:   pathParams,
			Cached:       false,
		}

		results <- result
	}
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

	// Filter results - match if search term appears in URL, path, method, or name
	var results []*v1.SearchResult
	for _, metadata := range allMetadata {
		// Check if search term matches in any field
		matchesURL := strings.Contains(strings.ToLower(metadata.URL), searchTermLower)
		matchesPath := strings.Contains(strings.ToLower(metadata.Path), searchTermLower)
		matchesMethod := strings.Contains(strings.ToLower(metadata.Method), searchTermLower)
		matchesName := strings.Contains(strings.ToLower(metadata.Name), searchTermLower)

		if matchesURL || matchesPath || matchesMethod || matchesName {
			results = append(results, &v1.SearchResult{
				CollectionId: metadata.CollectionID,
				FilePath:     metadata.Path,
				FileCategory: string(metadata.FileCategory),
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

// scanRequestFiles scans a directory for request files based on collection type, excluding .della
// Deprecated: Use scanParsableFiles instead for full file categorization
func (s *Service) scanRequestFiles(rootPath string, collectionType collectionsinternal.CollectionType) ([]string, error) {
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

		// Check if it's a request file based on collection type
		if !info.IsDir() {
			isRequest := false
			switch collectionType {
			case collectionsinternal.CollectionTypeOpen:
				isRequest = opencollection.IsRequestFile(path)
			case collectionsinternal.CollectionTypeBru:
				isRequest = brucollection.IsRequestFile(path)
			}
			if isRequest {
				requestFiles = append(requestFiles, path)
			}
		}

		return nil
	})

	return requestFiles, err
}

// scanParsableFiles scans a directory for all parsable files based on collection type, excluding .della
// This includes collection metadata, folder metadata, environment files, and request files
func (s *Service) scanParsableFiles(rootPath string, collectionType collectionsinternal.CollectionType) ([]string, error) {
	var parsableFiles []string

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

		// Check if it's a parsable file based on collection type
		if !info.IsDir() {
			isParsable := false
			switch collectionType {
			case collectionsinternal.CollectionTypeOpen:
				isParsable = opencollection.IsParsableFile(path)
			case collectionsinternal.CollectionTypeBru:
				isParsable = brucollection.IsParsableFile(path)
			}
			if isParsable {
				parsableFiles = append(parsableFiles, path)
			}
		}

		return nil
	})

	return parsableFiles, err
}

// handleWatcherEvents handles file system events from the watcher (silent background updates)
func (s *Service) handleWatcherEvents(ctx context.Context, cw *collectionsinternal.CollectionWatcher, collectionID, collectionPath string, collectionType collectionsinternal.CollectionType) {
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
				s.handleFileChange(collectionID, collectionPath, event.Name, relPath, collectionType)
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
func (s *Service) handleFileChange(collectionID, collectionPath, filePath, relPath string, collectionType collectionsinternal.CollectionType) {
	// Check if it's a parsable file based on collection type
	isParsable := false
	switch collectionType {
	case collectionsinternal.CollectionTypeOpen:
		isParsable = opencollection.IsParsableFile(filePath)
	case collectionsinternal.CollectionTypeBru:
		isParsable = brucollection.IsParsableFile(filePath)
	}

	if !isParsable {
		return
	}

	// Parse metadata based on collection type
	log.Printf("[WATCHER] Collection %s: Detected change in %s, updating cache", collectionID, relPath)

	var fileCategory collectionsinternal.FileCategory
	var itemType, method, url, name string
	var pathParams []string
	var seq int
	var fileMTime time.Time

	switch collectionType {
	case collectionsinternal.CollectionTypeOpen:
		metadata, err := opencollection.ParseItemMetadata(s.fs, filePath)
		if err != nil {
			log.Printf("[WATCHER ERROR] Collection %s: Failed to parse %s: %v", collectionID, relPath, err)
			return
		}
		fileCategory = collectionsinternal.FileCategory(metadata.FileCategory)
		itemType = metadata.Type
		method = metadata.Method
		url = metadata.URL
		pathParams = metadata.PathParams
		name = metadata.Name
		seq = metadata.Seq
		fileMTime = metadata.MTime

	case collectionsinternal.CollectionTypeBru:
		metadata, err := brucollection.ParseItemMetadata(s.fs, filePath)
		if err != nil {
			log.Printf("[WATCHER ERROR] Collection %s: Failed to parse %s: %v", collectionID, relPath, err)
			return
		}
		fileCategory = collectionsinternal.FileCategory(metadata.FileCategory)
		itemType = metadata.Type
		method = metadata.Method
		url = metadata.URL
		pathParams = metadata.PathParams
		name = metadata.Name
		seq = metadata.Seq
		fileMTime = metadata.MTime

	default:
		log.Printf("[WATCHER ERROR] Collection %s: Unknown collection type %s", collectionID, collectionType)
		return
	}

	// Store in cache
	cacheMetadata := &collectionsinternal.ItemMetadata{
		Path:         relPath,
		FileCategory: fileCategory,
		Type:         itemType,
		Method:       method,
		URL:          url,
		PathParams:   pathParams,
		Name:         name,
		Seq:          seq,
		MTime:        fileMTime,
		CollectionID: collectionID,
	}
	if err := collectionsinternal.StoreItemMetadata(s.db, cacheMetadata); err != nil {
		log.Printf("[WATCHER ERROR] Collection %s: Failed to store metadata for %s: %v", collectionID, relPath, err)
	} else {
		log.Printf("[WATCHER] Collection %s: Updated cache for %s (category: %s, type: %s, method: %s, url: %s, name: %s)",
			collectionID, relPath, fileCategory, itemType, method, url, name)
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

// UnmountCollection stops watching a collection for file changes
func (s *Service) UnmountCollection(ctx context.Context, req *v1.UnmountCollectionRequest) (*v1.UnmountCollectionResponse, error) {
	if req.CollectionId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "collection_id is required")
	}

	// Check if collection is mounted
	_, wasMounted := s.watcherManager.Get(req.CollectionId)

	// Remove the watcher (this will close the file watcher and cancel the context)
	if err := s.watcherManager.Remove(req.CollectionId); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to remove watcher: %v", err)
	}

	if wasMounted {
		log.Printf("Unmounted collection %s", req.CollectionId)
	}

	return &v1.UnmountCollectionResponse{
		WasMounted: wasMounted,
	}, nil
}

// UnlinkCollection removes a collection from the application
// This stops any file watchers, clears all cached items, and removes the collection from storage
// It does NOT delete the .della directory on disk
func (s *Service) UnlinkCollection(ctx context.Context, req *v1.UnlinkCollectionRequest) (*v1.UnlinkCollectionResponse, error) {
	if req.CollectionId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "collection_id is required")
	}

	// First, unmount if mounted (stops file watchers)
	if _, mounted := s.watcherManager.Get(req.CollectionId); mounted {
		if err := s.watcherManager.Remove(req.CollectionId); err != nil {
			log.Printf("Warning: failed to remove watcher for collection %s: %v", req.CollectionId, err)
		} else {
			log.Printf("Unmounted collection %s during unlink", req.CollectionId)
		}
	}

	// Delete all cached metadata for this collection
	itemsRemoved, err := collectionsinternal.DeleteCollectionMetadata(s.db, req.CollectionId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete collection metadata: %v", err)
	}
	log.Printf("Removed %d cached items for collection %s", itemsRemoved, req.CollectionId)

	// Delete the collection record from storage
	if err := collectionsinternal.DeleteCollection(s.db, req.CollectionId); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete collection: %v", err)
	}
	log.Printf("Unlinked collection %s", req.CollectionId)

	return &v1.UnlinkCollectionResponse{
		ItemsRemoved: int32(itemsRemoved),
	}, nil
}
