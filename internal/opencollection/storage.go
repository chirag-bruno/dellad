package opencollection

import (
	"encoding/json"
	"fmt"

	"go.etcd.io/bbolt"
)

const collectionsBucket = "collections"

// CollectionRecord represents the data stored in the database
type CollectionRecord struct {
	ID      string `json:"id"`
	Path    string `json:"path"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Summary string `json:"summary"`
	Bundled bool   `json:"bundled"`
}

// StoreCollection stores a collection record in the database
func StoreCollection(db *bbolt.DB, record CollectionRecord) error {
	return db.Update(func(tx *bbolt.Tx) error {
		// Get or create the collections bucket
		bucket, err := tx.CreateBucketIfNotExists([]byte(collectionsBucket))
		if err != nil {
			return fmt.Errorf("failed to create collections bucket: %w", err)
		}

		// Serialize the record to JSON
		data, err := json.Marshal(record)
		if err != nil {
			return fmt.Errorf("failed to marshal collection record: %w", err)
		}

		// Store with ID as key
		if err := bucket.Put([]byte(record.ID), data); err != nil {
			return fmt.Errorf("failed to store collection: %w", err)
		}

		return nil
	})
}

// GetCollection retrieves a collection record from the database
func GetCollection(db *bbolt.DB, id string) (*CollectionRecord, error) {
	var record *CollectionRecord
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(collectionsBucket))
		if bucket == nil {
			return fmt.Errorf("collections bucket does not exist")
		}

		data := bucket.Get([]byte(id))
		if data == nil {
			return fmt.Errorf("collection not found: %s", id)
		}

		var r CollectionRecord
		if err := json.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("failed to unmarshal collection record: %w", err)
		}

		record = &r
		return nil
	})

	if err != nil {
		return nil, err
	}

	return record, nil
}
