package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"
)

func TestNewBboltStore(t *testing.T) {
	t.Run("SuccessfulCreation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "test.db")

		store, err := NewBboltStore(dbPath)
		require.NoError(t, err)
		require.NotNil(t, store)
		defer store.Close()

		assert.Equal(t, dbPath, store.GetPath())
		assert.NotNil(t, store.GetDB())

		// Verify root buckets were created
		err = store.db.View(func(tx *bbolt.Tx) error {
			for _, bucketName := range []string{"queues", "metrics", "config"} {
				bucket := tx.Bucket([]byte(bucketName))
				assert.NotNil(t, bucket, "Root bucket '%s' should exist", bucketName)
			}
			return nil
		})
		require.NoError(t, err)
	})

	t.Run("CreateDirectoryIfNotExists", func(t *testing.T) {
		tmpDir := t.TempDir()
		nestedPath := filepath.Join(tmpDir, "nested", "dir", "test.db")

		store, err := NewBboltStore(nestedPath)
		require.NoError(t, err)
		require.NotNil(t, store)
		defer store.Close()

		// Verify directory was created
		dir := filepath.Dir(nestedPath)
		info, err := os.Stat(dir)
		require.NoError(t, err)
		assert.True(t, info.IsDir())
	})

	t.Run("ReuseExistingDatabase", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "test.db")

		// Create first store
		store1, err := NewBboltStore(dbPath)
		require.NoError(t, err)
		require.NotNil(t, store1)

		// Create a queue to verify persistence
		err = store1.CreateQueueBuckets("test-queue")
		require.NoError(t, err)

		store1.Close()

		// Reopen database
		store2, err := NewBboltStore(dbPath)
		require.NoError(t, err)
		require.NotNil(t, store2)
		defer store2.Close()

		// Verify queue still exists
		assert.True(t, store2.IsQueueInitialized("test-queue"))
	})

	t.Run("InvalidPath", func(t *testing.T) {
		// Try to create database in a path that cannot be created
		store, err := NewBboltStore("/invalid/path/that/does/not/exist/test.db")
		if store != nil {
			defer store.Close()
		}

		// Should fail if the directory cannot be created
		// Note: This test may behave differently depending on permissions
		if err == nil && store != nil {
			t.Skip("Skipping test - system allows creating paths in /invalid")
		}
	})
}

func TestBboltStore_CreateQueueBuckets(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	t.Run("CreateNewQueue", func(t *testing.T) {
		err := store.CreateQueueBuckets("my-queue")
		require.NoError(t, err)

		// Verify all status buckets were created
		err = store.db.View(func(tx *bbolt.Tx) error {
			queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte("my-queue"))
			require.NotNil(t, queueBucket)

			for _, status := range []string{"pending", "processing", "completed", "failed"} {
				statusBucket := queueBucket.Bucket([]byte(status))
				assert.NotNil(t, statusBucket, "Status bucket '%s' should exist", status)
			}
			return nil
		})
		require.NoError(t, err)

		// Verify internal cache was updated
		buckets, exists := store.buckets["my-queue"]
		assert.True(t, exists)
		assert.Equal(t, []string{"pending", "processing", "completed", "failed"}, buckets)
	})

	t.Run("CreateMultipleQueues", func(t *testing.T) {
		queues := []string{"queue-1", "queue-2", "queue-3"}
		for _, queueName := range queues {
			err := store.CreateQueueBuckets(queueName)
			require.NoError(t, err)
		}

		// Verify all queues exist
		for _, queueName := range queues {
			assert.True(t, store.IsQueueInitialized(queueName))
		}
	})

	t.Run("IdempotentCreation", func(t *testing.T) {
		queueName := "idempotent-queue"

		// Create queue multiple times
		for i := 0; i < 3; i++ {
			err := store.CreateQueueBuckets(queueName)
			require.NoError(t, err)
		}

		// Verify queue still exists and is valid
		assert.True(t, store.IsQueueInitialized(queueName))
	})
}

func TestBboltStore_IsQueueInitialized(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	t.Run("ExistingQueue", func(t *testing.T) {
		err := store.CreateQueueBuckets("existing-queue")
		require.NoError(t, err)

		assert.True(t, store.IsQueueInitialized("existing-queue"))
	})

	t.Run("NonExistentQueue", func(t *testing.T) {
		assert.False(t, store.IsQueueInitialized("non-existent-queue"))
	})

	t.Run("CachedQueue", func(t *testing.T) {
		// Add queue to cache manually
		queueName := "cached-queue"
		store.buckets[queueName] = []string{"pending", "processing", "completed", "failed"}

		assert.True(t, store.IsQueueInitialized(queueName))
	})

	t.Run("QueueInDatabaseButNotInCache", func(t *testing.T) {
		queueName := "db-only-queue"

		// Create queue buckets directly in database
		err := store.db.Update(func(tx *bbolt.Tx) error {
			queuesBucket := tx.Bucket([]byte("queues"))
			queueBucket, err := queuesBucket.CreateBucketIfNotExists([]byte(queueName))
			if err != nil {
				return err
			}

			for _, status := range []string{"pending", "processing", "completed", "failed"} {
				if _, err := queueBucket.CreateBucketIfNotExists([]byte(status)); err != nil {
					return err
				}
			}
			return nil
		})
		require.NoError(t, err)

		// Verify IsQueueInitialized finds it in database and updates cache
		assert.True(t, store.IsQueueInitialized(queueName))

		// Verify cache was updated
		_, exists := store.buckets[queueName]
		assert.True(t, exists)
	})
}

func TestBboltStore_GetDB(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	db := store.GetDB()
	require.NotNil(t, db)

	// Verify we can use the database
	err = db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte("queues"))
		assert.NotNil(t, bucket)
		return nil
	})
	require.NoError(t, err)
}

func TestBboltStore_GetPath(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	assert.Equal(t, dbPath, store.GetPath())
}

func TestBboltStore_Close(t *testing.T) {
	t.Run("CloseOpenStore", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "test.db")
		store, err := NewBboltStore(dbPath)
		require.NoError(t, err)
		require.NotNil(t, store)

		err = store.Close()
		assert.NoError(t, err)

		// Verify database is closed by trying to access it
		err = store.db.View(func(tx *bbolt.Tx) error {
			return nil
		})
		assert.Error(t, err)
	})

	t.Run("CloseNilDatabase", func(t *testing.T) {
		store := &BboltStore{
			db:      nil,
			path:    "/tmp/test.db",
			buckets: make(map[string][]string),
		}

		err := store.Close()
		assert.NoError(t, err)
	})

	t.Run("DoubleClose", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "test.db")
		store, err := NewBboltStore(dbPath)
		require.NoError(t, err)
		require.NotNil(t, store)

		err = store.Close()
		assert.NoError(t, err)

		// Second close might return error (depends on bbolt implementation)
		// Just verify it doesn't panic
		_ = store.Close()
	})
}

func TestBboltStore_Integration(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "integration.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	t.Run("CreateMultipleQueuesAndVerify", func(t *testing.T) {
		queues := []string{"high-priority", "medium-priority", "low-priority"}

		// Create all queues
		for _, queueName := range queues {
			err := store.CreateQueueBuckets(queueName)
			require.NoError(t, err)
		}

		// Verify all queues and their buckets
		err = store.db.View(func(tx *bbolt.Tx) error {
			queuesBucket := tx.Bucket([]byte("queues"))
			require.NotNil(t, queuesBucket)

			for _, queueName := range queues {
				queueBucket := queuesBucket.Bucket([]byte(queueName))
				require.NotNil(t, queueBucket, "Queue '%s' should exist", queueName)

				for _, status := range []string{"pending", "processing", "completed", "failed"} {
					statusBucket := queueBucket.Bucket([]byte(status))
					assert.NotNil(t, statusBucket, "Status bucket '%s/%s' should exist", queueName, status)
				}
			}
			return nil
		})
		require.NoError(t, err)

		// Verify all queues are initialized
		for _, queueName := range queues {
			assert.True(t, store.IsQueueInitialized(queueName))
		}
	})

	t.Run("PersistenceAcrossReopens", func(t *testing.T) {
		queueName := "persistent-queue"
		err := store.CreateQueueBuckets(queueName)
		require.NoError(t, err)

		// Close and reopen
		store.Close()
		store, err = NewBboltStore(dbPath)
		require.NoError(t, err)
		defer store.Close()

		// Verify queue still exists
		assert.True(t, store.IsQueueInitialized(queueName))

		// Verify all buckets still exist
		err = store.db.View(func(tx *bbolt.Tx) error {
			queueBucket := tx.Bucket([]byte("queues")).Bucket([]byte(queueName))
			require.NotNil(t, queueBucket)

			for _, status := range []string{"pending", "processing", "completed", "failed"} {
				statusBucket := queueBucket.Bucket([]byte(status))
				assert.NotNil(t, statusBucket)
			}
			return nil
		})
		require.NoError(t, err)
	})
}

// Benchmark tests
func BenchmarkBboltStore_CreateQueueBuckets(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(b, err)
	defer store.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queueName := fmt.Sprintf("queue-%d", i)
		err := store.CreateQueueBuckets(queueName)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBboltStore_IsQueueInitialized(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	store, err := NewBboltStore(dbPath)
	require.NoError(b, err)
	defer store.Close()

	// Create some queues
	for i := 0; i < 10; i++ {
		err := store.CreateQueueBuckets(fmt.Sprintf("queue-%d", i))
		require.NoError(b, err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		queueName := fmt.Sprintf("queue-%d", i%10)
		_ = store.IsQueueInitialized(queueName)
	}
}
