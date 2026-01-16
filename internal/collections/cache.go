package collections

import (
	"encoding/json"
	"fmt"
	"time"

	"go.etcd.io/bbolt"
)

const cacheBucket = "collection_cache"

// ItemMetadata represents cached metadata for a request item
type ItemMetadata struct {
	Path         string    `json:"path"`          // Relative path from collection root
	Type         string    `json:"type"`          // "http", "graphql", "grpc", "websocket"
	Method       string    `json:"method"`        // HTTP method (for http/graphql)
	URL          string    `json:"url"`           // Request URL
	PathParams   []string  `json:"path_params"`   // Path parameters
	MTime        time.Time `json:"mtime"`         // File modification time
	CollectionID string    `json:"collection_id"` // Collection ID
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
