package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
)

type BboltStore struct {
	db      *bbolt.DB
	path    string
	buckets map[string][]string // queue_name -> bucket_names
}

func NewBboltStore(path string) (*BboltStore, error) {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory for bbolt store: %w", err)
	}

	db, err := bbolt.Open(path, 0600, &bbolt.Options{
		Timeout: 1 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open bbolt database: %w", err)
	}

	store := &BboltStore{
		db:      db,
		path:    path,
		buckets: make(map[string][]string),
	}

	if err := store.initBuckets(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize buckets: %w", err)
	}

	return store, nil
}

func (s *BboltStore) initBuckets() error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		// Create root buckets
		for _, root := range []string{"queues", "metrics", "config"} {
			if _, err := tx.CreateBucketIfNotExists([]byte(root)); err != nil {
				return fmt.Errorf("failed to create root bucket %s: %w", root, err)
			}
		}
		return nil
	})
}

// CreateQueueBuckets creates the necessary buckets for a queue
func (s *BboltStore) CreateQueueBuckets(queueName string) error {
	statusBuckets := []string{"pending", "processing", "completed", "failed"}
	s.buckets[queueName] = statusBuckets

	return s.db.Update(func(tx *bbolt.Tx) error {
		queuesBucket := tx.Bucket([]byte("queues"))
		queueBucket, err := queuesBucket.CreateBucketIfNotExists([]byte(queueName))
		if err != nil {
			return fmt.Errorf("failed to create queue bucket %s: %w", queueName, err)
		}

		// Create status buckets for this queue
		for _, status := range statusBuckets {
			if _, err := queueBucket.CreateBucketIfNotExists([]byte(status)); err != nil {
				return fmt.Errorf("failed to create status bucket %s/%s: %w", queueName, status, err)
			}
		}

		return nil
	})
}

// GetDB returns the underlying bbolt database
func (s *BboltStore) GetDB() *bbolt.DB {
	return s.db
}

// Close closes the bbolt database
func (s *BboltStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// GetPath returns the database file path
func (s *BboltStore) GetPath() string {
	return s.path
}

// IsQueueInitialized checks if a queue has been initialized
func (s *BboltStore) IsQueueInitialized(queueName string) bool {
	_, exists := s.buckets[queueName]
	if !exists {
		// Check if buckets exist in database
		err := s.db.View(func(tx *bbolt.Tx) error {
			queuesBucket := tx.Bucket([]byte("queues"))
			if queuesBucket == nil {
				return fmt.Errorf("queues bucket not found")
			}
			queueBucket := queuesBucket.Bucket([]byte(queueName))
			if queueBucket == nil {
				return fmt.Errorf("queue bucket not found")
			}
			return nil
		})
		if err == nil {
			// Queue exists in database, update our cache
			s.buckets[queueName] = []string{"pending", "processing", "completed", "failed"}
			exists = true
		}
	}
	return exists
}