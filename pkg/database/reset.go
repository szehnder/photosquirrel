package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ResetUtility provides functionality to reset application data with user confirmation
type ResetUtility struct {
	dataPath     string
	backupDir    string
	databasePath string
}

// NewResetUtility creates a new reset utility
func NewResetUtility(dataPath string) *ResetUtility {
	return &ResetUtility{
		dataPath:     dataPath,
		backupDir:    filepath.Join(dataPath, "backups"),
		databasePath: filepath.Join(dataPath, "imagehoarder.db"),
	}
}

// ResetOptions configures what data to reset
type ResetOptions struct {
	Database       bool `json:"database"`
	Backups        bool `json:"backups"`
	QueueData      bool `json:"queue_data"`
	CreateBackup   bool `json:"create_backup"`
	ConfirmDelete  bool `json:"confirm_delete"`
}

// DefaultResetOptions returns safe default options
func DefaultResetOptions() ResetOptions {
	return ResetOptions{
		Database:      true,
		Backups:       false, // Keep backups by default for safety
		QueueData:     true,
		CreateBackup:  true, // Always create backup before reset
		ConfirmDelete: true, // Always require confirmation
	}
}

// GetDataInfo returns information about what data exists and would be deleted
func (r *ResetUtility) GetDataInfo() (map[string]interface{}, error) {
	info := make(map[string]interface{})

	// Database info
	if dbStat, err := os.Stat(r.databasePath); err == nil {
		info["database"] = map[string]interface{}{
			"exists":      true,
			"size_bytes":  dbStat.Size(),
			"modified_at": dbStat.ModTime(),
			"path":        r.databasePath,
		}
	} else {
		info["database"] = map[string]interface{}{
			"exists": false,
			"path":   r.databasePath,
		}
	}

	// Queue data info
	queuePath := filepath.Join(r.dataPath, "queues.db")
	if queueStat, err := os.Stat(queuePath); err == nil {
		info["queue_data"] = map[string]interface{}{
			"exists":      true,
			"size_bytes":  queueStat.Size(),
			"modified_at": queueStat.ModTime(),
			"path":        queuePath,
		}
	} else {
		info["queue_data"] = map[string]interface{}{
			"exists": false,
			"path":   queuePath,
		}
	}

	// Backup info
	backupInfo := make(map[string]interface{})
	if entries, err := os.ReadDir(r.backupDir); err == nil {
		backupFiles := []map[string]interface{}{}
		var totalSize int64

		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".db") {
				if info, err := entry.Info(); err == nil {
					backupFiles = append(backupFiles, map[string]interface{}{
						"name":        entry.Name(),
						"size_bytes":  info.Size(),
						"modified_at": info.ModTime(),
					})
					totalSize += info.Size()
				}
			}
		}

		backupInfo["exists"] = len(backupFiles) > 0
		backupInfo["count"] = len(backupFiles)
		backupInfo["total_size_bytes"] = totalSize
		backupInfo["files"] = backupFiles
		backupInfo["path"] = r.backupDir
	} else {
		backupInfo["exists"] = false
		backupInfo["path"] = r.backupDir
	}

	info["backups"] = backupInfo

	// Data directory info
	if dirStat, err := os.Stat(r.dataPath); err == nil {
		info["data_directory"] = map[string]interface{}{
			"exists": true,
			"path":   r.dataPath,
			"modified_at": dirStat.ModTime(),
		}
	} else {
		info["data_directory"] = map[string]interface{}{
			"exists": false,
			"path":   r.dataPath,
		}
	}

	return info, nil
}

// ValidateResetOperation checks if the reset operation is safe and valid
func (r *ResetUtility) ValidateResetOperation(options ResetOptions) error {
	if !options.ConfirmDelete {
		return fmt.Errorf("reset operation requires explicit confirmation")
	}

	// Check if data directory exists
	if _, err := os.Stat(r.dataPath); os.IsNotExist(err) {
		return fmt.Errorf("data directory does not exist: %s", r.dataPath)
	}

	// Warn about backup creation if database exists
	if _, err := os.Stat(r.databasePath); err == nil && options.Database && !options.CreateBackup {
		return fmt.Errorf("refusing to delete database without creating backup first - set CreateBackup to true")
	}

	return nil
}

// PerformReset executes the data reset operation
func (r *ResetUtility) PerformReset(options ResetOptions) error {
	if err := r.ValidateResetOperation(options); err != nil {
		return fmt.Errorf("reset validation failed: %w", err)
	}

	results := make(map[string]interface{})

	// Create backup if requested and database exists
	if options.CreateBackup && options.Database {
		if _, err := os.Stat(r.databasePath); err == nil {
			// Create migration manager for backup functionality
			backupPath, err := r.createFinalBackup()
			if err != nil {
				return fmt.Errorf("failed to create backup before reset: %w", err)
			}
			results["backup_created"] = backupPath
		}
	}

	// Reset database
	if options.Database {
		if err := r.resetDatabase(); err != nil {
			return fmt.Errorf("failed to reset database: %w", err)
		}
		results["database_reset"] = true
	}

	// Reset queue data
	if options.QueueData {
		if err := r.resetQueueData(); err != nil {
			return fmt.Errorf("failed to reset queue data: %w", err)
		}
		results["queue_data_reset"] = true
	}

	// Reset backups (if explicitly requested)
	if options.Backups {
		if err := r.resetBackups(); err != nil {
			return fmt.Errorf("failed to reset backups: %w", err)
		}
		results["backups_reset"] = true
	}

	return nil
}

// createFinalBackup creates a backup specifically for the reset operation
func (r *ResetUtility) createFinalBackup() (string, error) {
	// Ensure backup directory exists
	if err := os.MkdirAll(r.backupDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create backup directory: %w", err)
	}

	timestamp := time.Now().Format("20060102_150405")
	backupPath := filepath.Join(r.backupDir, fmt.Sprintf("imagehoarder_reset_%s.db", timestamp))

	// Read source database
	sourceData, err := os.ReadFile(r.databasePath)
	if err != nil {
		return "", fmt.Errorf("failed to read source database: %w", err)
	}

	// Write backup file
	if err := os.WriteFile(backupPath, sourceData, 0644); err != nil {
		return "", fmt.Errorf("failed to write backup: %w", err)
	}

	return backupPath, nil
}

// resetDatabase removes the main database file and related files
func (r *ResetUtility) resetDatabase() error {
	filesToRemove := []string{
		r.databasePath,
		r.databasePath + "-shm",
		r.databasePath + "-wal",
		r.databasePath + "-journal",
	}

	for _, filePath := range filesToRemove {
		if _, err := os.Stat(filePath); err == nil {
			if err := os.Remove(filePath); err != nil {
				return fmt.Errorf("failed to remove %s: %w", filePath, err)
			}
		}
	}

	return nil
}

// resetQueueData removes queue-related database files
func (r *ResetUtility) resetQueueData() error {
	queueFiles := []string{
		"queues.db",
		"queues.db-shm",
		"queues.db-wal",
		"queues.db-journal",
	}

	for _, fileName := range queueFiles {
		filePath := filepath.Join(r.dataPath, fileName)
		if _, err := os.Stat(filePath); err == nil {
			if err := os.Remove(filePath); err != nil {
				return fmt.Errorf("failed to remove %s: %w", filePath, err)
			}
		}
	}

	return nil
}

// resetBackups removes all backup files
func (r *ResetUtility) resetBackups() error {
	if _, err := os.Stat(r.backupDir); os.IsNotExist(err) {
		return nil // Nothing to do
	}

	entries, err := os.ReadDir(r.backupDir)
	if err != nil {
		return fmt.Errorf("failed to read backup directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".db") {
			filePath := filepath.Join(r.backupDir, entry.Name())
			if err := os.Remove(filePath); err != nil {
				return fmt.Errorf("failed to remove backup %s: %w", entry.Name(), err)
			}
		}
	}

	return nil
}

// GetResetConfirmationMessage returns a message for user confirmation
func (r *ResetUtility) GetResetConfirmationMessage(options ResetOptions) (string, error) {
	info, err := r.GetDataInfo()
	if err != nil {
		return "", err
	}

	var message strings.Builder
	message.WriteString("⚠️  DATA RESET CONFIRMATION ⚠️\n\n")
	message.WriteString("This operation will permanently delete the following data:\n\n")

	if options.Database {
		if dbInfo, ok := info["database"].(map[string]interface{}); ok && dbInfo["exists"].(bool) {
			sizeBytes := dbInfo["size_bytes"].(int64)
			message.WriteString(fmt.Sprintf("• Main Database: %s (%.2f MB)\n",
				dbInfo["path"], float64(sizeBytes)/1024/1024))
			message.WriteString("  - All scan results and image metadata\n")
			message.WriteString("  - All duplicate detection results\n")
			message.WriteString("  - All classification data\n")
		} else {
			message.WriteString("• Main Database: (does not exist)\n")
		}
	}

	if options.QueueData {
		if queueInfo, ok := info["queue_data"].(map[string]interface{}); ok && queueInfo["exists"].(bool) {
			sizeBytes := queueInfo["size_bytes"].(int64)
			message.WriteString(fmt.Sprintf("• Queue Data: %s (%.2f MB)\n",
				queueInfo["path"], float64(sizeBytes)/1024/1024))
			message.WriteString("  - All pending and completed tasks\n")
		} else {
			message.WriteString("• Queue Data: (does not exist)\n")
		}
	}

	if options.Backups {
		if backupInfo, ok := info["backups"].(map[string]interface{}); ok && backupInfo["exists"].(bool) {
			count := backupInfo["count"].(int)
			totalSize := backupInfo["total_size_bytes"].(int64)
			message.WriteString(fmt.Sprintf("• Backup Files: %d files (%.2f MB total)\n",
				count, float64(totalSize)/1024/1024))
		} else {
			message.WriteString("• Backup Files: (none exist)\n")
		}
	}

	message.WriteString("\n📁 Data Location: ")
	message.WriteString(r.dataPath)
	message.WriteString("\n\n")

	if options.CreateBackup && options.Database {
		message.WriteString("✅ A final backup will be created before deletion\n")
	}

	message.WriteString("\n⚠️  THIS ACTION CANNOT BE UNDONE ⚠️\n")
	message.WriteString("\nYour original image files will NOT be affected - only the\n")
	message.WriteString("application's stored data about scans and duplicates will be deleted.\n")

	return message.String(), nil
}