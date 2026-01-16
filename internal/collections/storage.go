package collections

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

// ListAllCollections retrieves all collection records from the database
// This function is safe for concurrent use - multiple readers can call this simultaneously
func ListAllCollections(db *bbolt.DB) ([]CollectionRecord, error) {
	var records []CollectionRecord
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(collectionsBucket))
		if bucket == nil {
			// If bucket doesn't exist, return empty list
			return nil
		}

		// Build the records slice inside the transaction
		// Since we unmarshal (copy) the data, it's safe to use after the transaction ends
		return bucket.ForEach(func(k, v []byte) error {
			var record CollectionRecord
			if err := json.Unmarshal(v, &record); err != nil {
				return fmt.Errorf("failed to unmarshal collection record: %w", err)
			}
			records = append(records, record)
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return records, nil
}

// GetCollection retrieves a single collection record by ID
func GetCollection(db *bbolt.DB, id string) (*CollectionRecord, error) {
	var record *CollectionRecord
	err := db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(collectionsBucket))
		if bucket == nil {
			return fmt.Errorf("collections bucket does not exist")
		}

		data := bucket.Get([]byte(id))
		if data == nil {
			return fmt.Errorf("collection with id %s not found", id)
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
