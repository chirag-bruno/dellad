package collections

import (
	"encoding/json"
	"fmt"
	"time"

	"go.etcd.io/bbolt"
)

const cacheBucket = "collection_cache"

// FileCategory represents the type/category of a file in a collection
type FileCategory string

const (
	// FileCategoryCollection represents collection metadata files (collection.bru, opencollection.yml/yaml)
	FileCategoryCollection FileCategory = "collection"
	// FileCategoryFolder represents folder metadata files (folder.bru, folder.yml/yaml)
	FileCategoryFolder FileCategory = "folder"
	// FileCategoryRequest represents request files (other .bru/.yml/.yaml files)
	FileCategoryRequest FileCategory = "request"
	// FileCategoryEnvironment represents environment files (files in environments/ directory)
	FileCategoryEnvironment FileCategory = "environment"
)

// ItemMetadata represents cached metadata for a file in a collection
type ItemMetadata struct {
	Path         string       `json:"path"`          // Relative path from collection root
	FileCategory FileCategory `json:"file_category"` // Category of the file (collection, folder, request, environment)
	Type         string       `json:"type"`          // "http", "graphql", "grpc", "websocket" (for requests) or empty for other categories
	Method       string       `json:"method"`        // HTTP method (for http/graphql requests)
	URL          string       `json:"url"`           // Request URL (for requests)
	PathParams   []string     `json:"path_params"`   // Path parameters (for requests)
	Name         string       `json:"name"`          // Name from metadata (for folders/environments)
	Seq          int          `json:"seq"`           // Sequence number (for folders)
	MTime        time.Time    `json:"mtime"`         // File modification time
	CollectionID string       `json:"collection_id"` // Collection ID
}

// StoreItemMetadata stores item metadata in the cache
func StoreItemMetadata(db *bbolt.DB, metadata *ItemMetadata) error {
	return db.Update(func(tx *bbolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists([]byte(cacheBucket))
		if err != nil {
			return fmt.Errorf("failed to create cache bucket: %w", err)
		}

		key := fmt.Sprintf("%s:%s", metadata.CollectionID, metadata.Path)
		data, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}

		return bucket.Put([]byte(key), data)
	})
}

// StoreItemMetadataBatch stores multiple item metadata entries in a single transaction
// This is more efficient than calling StoreItemMetadata multiple times
func StoreItemMetadataBatch(db *bbolt.DB, items []*ItemMetadata) error {
	if len(items) == 0 {
		return nil
	}

	return db.Update(func(tx *bbolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists([]byte(cacheBucket))
		if err != nil {
			return fmt.Errorf("failed to create cache bucket: %w", err)
		}

		for _, metadata := range items {
			key := fmt.Sprintf("%s:%s", metadata.CollectionID, metadata.Path)
			data, err := json.Marshal(metadata)
			if err != nil {
				return fmt.Errorf("failed to marshal metadata for %s: %w", key, err)
			}

			if err := bucket.Put([]byte(key), data); err != nil {
				return fmt.Errorf("failed to store metadata for %s: %w", key, err)
			}
		}

		return nil
	})
}

// GetItemMetadata retrieves item metadata from the cache
func GetItemMetadata(db *bbolt.DB, collectionID, path string) (*ItemMetadata, error) {
	var metadata *ItemMetadata
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return nil // Bucket doesn't exist, return nil
		}

		key := fmt.Sprintf("%s:%s", collectionID, path)
		data := bucket.Get([]byte(key))
		if data == nil {
			return nil // Not found, return nil
		}

		var m ItemMetadata
		if err := json.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
		metadata = &m
		return nil
	})

	if err != nil {
		return nil, err
	}

	return metadata, nil
}

// DeleteItemMetadata removes item metadata from the cache
func DeleteItemMetadata(db *bbolt.DB, collectionID, path string) error {
	return db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return nil // Bucket doesn't exist, nothing to delete
		}

		key := fmt.Sprintf("%s:%s", collectionID, path)
		return bucket.Delete([]byte(key))
	})
}

// ListCollectionMetadata lists all metadata for a collection
func ListCollectionMetadata(db *bbolt.DB, collectionID string) ([]*ItemMetadata, error) {
	var metadataList []*ItemMetadata
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return nil // Bucket doesn't exist, return empty list
		}

		prefix := []byte(collectionID + ":")
		cursor := bucket.Cursor()
		for k, v := cursor.Seek(prefix); k != nil && len(k) > len(prefix) && string(k[:len(prefix)]) == string(prefix); k, v = cursor.Next() {
			var m ItemMetadata
			if err := json.Unmarshal(v, &m); err != nil {
				return fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
			metadataList = append(metadataList, &m)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return metadataList, nil
}

// ListAllMetadata lists all metadata across all collections
// TODO: This can be firther optimized by not using for loop
func ListAllMetadata(db *bbolt.DB) ([]*ItemMetadata, error) {
	var metadataList []*ItemMetadata
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return nil // Bucket doesn't exist, return empty list
		}

		return bucket.ForEach(func(k, v []byte) error {
			var m ItemMetadata
			if err := json.Unmarshal(v, &m); err != nil {
				return fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
			metadataList = append(metadataList, &m)
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return metadataList, nil
}

// DeleteCollectionMetadata deletes all metadata for a collection from the cache
// Returns the number of items deleted
func DeleteCollectionMetadata(db *bbolt.DB, collectionID string) (int, error) {
	var deletedCount int
	err := db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(cacheBucket))
		if bucket == nil {
			return nil // Bucket doesn't exist, nothing to delete
		}

		// Collect keys to delete (can't delete while iterating)
		var keysToDelete [][]byte
		prefix := []byte(collectionID + ":")
		cursor := bucket.Cursor()
		for k, _ := cursor.Seek(prefix); k != nil && len(k) >= len(prefix) && string(k[:len(prefix)]) == string(prefix); k, _ = cursor.Next() {
			// Make a copy of the key since cursor keys are only valid during iteration
			keyCopy := make([]byte, len(k))
			copy(keyCopy, k)
			keysToDelete = append(keysToDelete, keyCopy)
		}

		// Delete all collected keys
		for _, key := range keysToDelete {
			if err := bucket.Delete(key); err != nil {
				return fmt.Errorf("failed to delete key %s: %w", string(key), err)
			}
			deletedCount++
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	return deletedCount, nil
}
