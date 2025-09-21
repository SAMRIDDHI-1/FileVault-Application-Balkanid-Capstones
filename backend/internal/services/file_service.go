package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"filevault/internal/config"
	"filevault/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type FileService struct {
	db  *sql.DB
	cfg *config.Config
}

func NewFileService(db *sql.DB, cfg *config.Config) *FileService {
	return &FileService{
		db:  db,
		cfg: cfg,
	}
}

// HandleUpload handles file upload requests
func (s *FileService) HandleUpload(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Parse multipart form
	err := c.Request.ParseMultipartForm(s.cfg.MaxFileSize)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file too large"})
		return
	}

	form := c.Request.MultipartForm
	files := form.File["files"]
	
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no files provided"})
		return
	}

	var uploadedFiles []map[string]interface{}
	var totalSize int64

	// Calculate total size
	for _, fileHeader := range files {
		totalSize += fileHeader.Size
	}

	// Check user quota
	if !s.checkUserQuota(userID, totalSize) {
		c.JSON(http.StatusForbidden, gin.H{"error": "storage quota exceeded"})
		return
	}

	// Process each file
	for _, fileHeader := range files {
		result, err := s.processFileUpload(fileHeader, userID, c)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		uploadedFiles = append(uploadedFiles, result)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "files uploaded successfully",
		"files":   uploadedFiles,
	})
}

// processFileUpload processes a single file upload
func (s *FileService) processFileUpload(fileHeader *multipart.FileHeader, userID string, c *gin.Context) (map[string]interface{}, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Validate file size
	if fileHeader.Size > s.cfg.MaxFileSize {
		return nil, errors.New("file size exceeds limit")
	}

	// Read file content for hashing and validation
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	// Validate MIME type
	mimeType := http.DetectContentType(content)
	if !s.isAllowedMimeType(mimeType) {
		return nil, errors.New("file type not allowed")
	}

	// Calculate SHA-256 hash
	hash := sha256.Sum256(content)
	hashString := hex.EncodeToString(hash[:])

	// Check for existing file hash (deduplication)
	fileHash, err := s.getOrCreateFileHash(hashString, content, mimeType, fileHeader.Filename)
	if err != nil {
		return nil, err
	}

	// Create file record
	fileRecord, err := s.createFileRecord(fileHash.ID, userID, fileHeader.Filename, c.PostForm("description"), c.PostFormArray("tags"))
	if err != nil {
		return nil, err
	}

	// Update storage usage only if it's a new file
	if fileHash.ReferenceCount == 1 {
		if err := s.updateUserStorage(userID, fileHeader.Size); err != nil {
			return nil, err
		}
	}

	return map[string]interface{}{
		"id":       fileRecord.ID,
		"name":     fileRecord.DisplayName,
		"size":     fileHash.FileSize,
		"mimeType": fileHash.MimeType,
		"hash":     fileHash.SHA256Hash,
		"isDupe":   fileHash.ReferenceCount > 1,
	}, nil
}

// getOrCreateFileHash gets existing file hash or creates new one
func (s *FileService) getOrCreateFileHash(hash string, content []byte, mimeType, filename string) (*models.FileHash, error) {
	fileHash := &models.FileHash{}
	
	// Try to get existing hash
	query := `SELECT id, sha256_hash, file_path, file_size, mime_type, reference_count, created_at FROM file_hashes WHERE sha256_hash = $1`
	err := s.db.QueryRow(query, hash).Scan(
		&fileHash.ID, &fileHash.SHA256Hash, &fileHash.FilePath, &fileHash.FileSize, 
		&fileHash.MimeType, &fileHash.ReferenceCount, &fileHash.CreatedAt,
	)

	if err == sql.ErrNoRows {
		// Create new file hash and save file
		filePath, err := s.saveFile(content, hash, filename)
		if err != nil {
			return nil, err
		}

		insertQuery := `
			INSERT INTO file_hashes (sha256_hash, file_path, file_size, mime_type, reference_count) 
			VALUES ($1, $2, $3, $4, 1) 
			RETURNING id, sha256_hash, file_path, file_size, mime_type, reference_count, created_at
		`
		
		err = s.db.QueryRow(insertQuery, hash, filePath, int64(len(content)), mimeType).Scan(
			&fileHash.ID, &fileHash.SHA256Hash, &fileHash.FilePath, &fileHash.FileSize, 
			&fileHash.MimeType, &fileHash.ReferenceCount, &fileHash.CreatedAt,
		)
		
		if err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		// Increment reference count
		updateQuery := `UPDATE file_hashes SET reference_count = reference_count + 1 WHERE id = $1`
		_, err = s.db.Exec(updateQuery, fileHash.ID)
		if err != nil {
			return nil, err
		}
		fileHash.ReferenceCount++
	}

	return fileHash, nil
}

// saveFile saves file content to disk
func (s *FileService) saveFile(content []byte, hash, originalName string) (string, error) {
	// Create upload directory if it doesn't exist
	if err := os.MkdirAll(s.cfg.UploadPath, 0755); err != nil {
		return "", err
	}

	// Use hash as filename with original extension
	ext := filepath.Ext(originalName)
	filename := hash + ext
	filePath := filepath.Join(s.cfg.UploadPath, filename)

	// Write file
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

// createFileRecord creates a file record in the database
func (s *FileService) createFileRecord(fileHashID, userID, originalName, description string, tags []string) (*models.File, error) {
	fileRecord := &models.File{}
	
	query := `
		INSERT INTO files (user_id, file_hash_id, original_name, display_name, description, tags, sharing_mode) 
		VALUES ($1, $2, $3, $4, $5, $6, 'private') 
		RETURNING id, user_id, file_hash_id, original_name, display_name, description, tags, folder_path, sharing_mode, download_count, created_at, updated_at
	`
	
	var desc sql.NullString
	if description != "" {
		desc.String = description
		desc.Valid = true
	}

	err := s.db.QueryRow(query, userID, fileHashID, originalName, originalName, desc, pq.Array(tags)).Scan(
		&fileRecord.ID, &fileRecord.UserID, &fileRecord.FileHashID, &fileRecord.OriginalName,
		&fileRecord.DisplayName, &fileRecord.Description, &fileRecord.Tags, &fileRecord.FolderPath,
		&fileRecord.SharingMode, &fileRecord.DownloadCount, &fileRecord.CreatedAt, &fileRecord.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return fileRecord, nil
}

// HandleDownload handles file download requests
func (s *FileService) HandleDownload(c *gin.Context) {
	fileID := c.Param("fileId")
	
	// Get file info
	fileInfo, err := s.GetFileByID(fileID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	// Check permissions
	userID := c.GetString("user_id")
	if !s.canAccessFile(fileInfo, userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Increment download count
	s.incrementDownloadCount(fileID)

	// Serve file
	c.File(fileInfo.FileHash.FilePath)
}

// GetFileByID retrieves a file by ID with hash info
func (s *FileService) GetFileByID(id string) (*models.File, error) {
	file := &models.File{}
	fileHash := &models.FileHash{}
	
	query := `
		SELECT 
			f.id, f.user_id, f.file_hash_id, f.original_name, f.display_name, f.description, 
			f.tags, f.folder_path, f.sharing_mode, f.download_count, f.created_at, f.updated_at,
			fh.id, fh.sha256_hash, fh.file_path, fh.file_size, fh.mime_type, fh.reference_count, fh.created_at
		FROM files f
		JOIN file_hashes fh ON f.file_hash_id = fh.id
		WHERE f.id = $1
	`
	
	err := s.db.QueryRow(query, id).Scan(
		&file.ID, &file.UserID, &file.FileHashID, &file.OriginalName, &file.DisplayName, 
		&file.Description, &file.Tags, &file.FolderPath, &file.SharingMode, &file.DownloadCount, 
		&file.CreatedAt, &file.UpdatedAt,
		&fileHash.ID, &fileHash.SHA256Hash, &fileHash.FilePath, &fileHash.FileSize, 
		&fileHash.MimeType, &fileHash.ReferenceCount, &fileHash.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	file.FileHash = fileHash
	return file, nil
}

// GetUserFiles retrieves files for a user with filtering
func (s *FileService) GetUserFiles(userID string, filter *models.FileFilter, limit, offset int) ([]*models.File, int, error) {
	baseQuery := `
		SELECT 
			f.id, f.user_id, f.file_hash_id, f.original_name, f.display_name, f.description, 
			f.tags, f.folder_path, f.sharing_mode, f.download_count, f.created_at, f.updated_at,
			fh.id, fh.sha256_hash, fh.file_path, fh.file_size, fh.mime_type, fh.reference_count, fh.created_at
		FROM files f
		JOIN file_hashes fh ON f.file_hash_id = fh.id
		WHERE f.user_id = $1
	`

	countQuery := `
		SELECT COUNT(*)
		FROM files f
		JOIN file_hashes fh ON f.file_hash_id = fh.id
		WHERE f.user_id = $1
	`

	args := []interface{}{userID}
	argIndex := 2

	// Apply filters
	whereClause, filterArgs := s.buildFilterClause(filter, &argIndex)
	if whereClause != "" {
		baseQuery += " AND " + whereClause
		countQuery += " AND " + whereClause
		args = append(args, filterArgs...)
	}

	// Get total count
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add ordering and pagination
	baseQuery += ` ORDER BY f.created_at DESC LIMIT $` + strconv.Itoa(argIndex) + ` OFFSET $` + strconv.Itoa(argIndex+1)
	args = append(args, limit, offset)

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []*models.File
	for rows.Next() {
		file := &models.File{}
		fileHash := &models.FileHash{}
		
		err := rows.Scan(
			&file.ID, &file.UserID, &file.FileHashID, &file.OriginalName, &file.DisplayName, 
			&file.Description, &file.Tags, &file.FolderPath, &file.SharingMode, &file.DownloadCount, 
			&file.CreatedAt, &file.UpdatedAt,
			&fileHash.ID, &fileHash.SHA256Hash, &fileHash.FilePath, &fileHash.FileSize, 
			&fileHash.MimeType, &fileHash.ReferenceCount, &fileHash.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		
		file.FileHash = fileHash
		files = append(files, file)
	}

	return files, total, nil
}

// buildFilterClause builds SQL WHERE clause based on filters
func (s *FileService) buildFilterClause(filter *models.FileFilter, argIndex *int) (string, []interface{}) {
	if filter == nil {
		return "", nil
	}

	var conditions []string
	var args []interface{}

	if filter.Search != nil && *filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(f.display_name ILIKE $%d OR f.description ILIKE $%d)", *argIndex, *argIndex))
		args = append(args, "%"+*filter.Search+"%")
		*argIndex++
	}

	if len(filter.MimeTypes) > 0 {
		conditions = append(conditions, fmt.Sprintf("fh.mime_type = ANY($%d)", *argIndex))
		args = append(args, pq.Array(filter.MimeTypes))
		*argIndex++
	}

	if len(filter.Tags) > 0 {
		conditions = append(conditions, fmt.Sprintf("f.tags && $%d", *argIndex))
		args = append(args, pq.Array(filter.Tags))
		*argIndex++
	}

	if filter.SizeMin != nil {
		conditions = append(conditions, fmt.Sprintf("fh.file_size >= $%d", *argIndex))
		args = append(args, *filter.SizeMin)
		*argIndex++
	}

	if filter.SizeMax != nil {
		conditions = append(conditions, fmt.Sprintf("fh.file_size <= $%d", *argIndex))
		args = append(args, *filter.SizeMax)
		*argIndex++
	}

	if filter.DateFrom != nil {
		conditions = append(conditions, fmt.Sprintf("f.created_at >= $%d", *argIndex))
		args = append(args, *filter.DateFrom)
		*argIndex++
	}

	if filter.DateTo != nil {
		conditions = append(conditions, fmt.Sprintf("f.created_at <= $%d", *argIndex))
		args = append(args, *filter.DateTo)
		*argIndex++
	}

	return strings.Join(conditions, " AND "), args
}

// DeleteFile deletes a file
func (s *FileService) DeleteFile(fileID, userID string) error {
	// Get file info
	file, err := s.GetFileByID(fileID)
	if err != nil {
		return err
	}

	// Check ownership
	if file.UserID != userID {
		return errors.New("unauthorized")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete file record
	_, err = tx.Exec("DELETE FROM files WHERE id = $1", fileID)
	if err != nil {
		return err
	}

	// Decrement reference count
	_, err = tx.Exec("UPDATE file_hashes SET reference_count = reference_count - 1 WHERE id = $1", file.FileHashID)
	if err != nil {
		return err
	}

	// If no more references, delete file hash and physical file
	var refCount int
	err = tx.QueryRow("SELECT reference_count FROM file_hashes WHERE id = $1", file.FileHashID).Scan(&refCount)
	if err != nil {
		return err
	}

	if refCount == 0 {
		// Delete physical file
		if err := os.Remove(file.FileHash.FilePath); err != nil && !os.IsNotExist(err) {
			return err
		}

		// Delete file hash
		_, err = tx.Exec("DELETE FROM file_hashes WHERE id = $1", file.FileHashID)
		if err != nil {
			return err
		}

		// Update user storage
		_, err = tx.Exec("UPDATE users SET storage_used = storage_used - $1 WHERE id = $2", file.FileHash.FileSize, userID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// UpdateFileSharing updates file sharing mode
func (s *FileService) UpdateFileSharing(fileID, userID, sharingMode string) error {
	query := `UPDATE files SET sharing_mode = $1 WHERE id = $2 AND user_id = $3`
	result, err := s.db.Exec(query, sharingMode, fileID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("file not found or unauthorized")
	}

	return nil
}

// GetStorageStats gets storage statistics for a user
func (s *FileService) GetStorageStats(userID string) (*models.StorageStats, error) {
	query := `
		SELECT 
			COALESCE(SUM(DISTINCT fh.file_size), 0) as total_used,
			COALESCE(SUM(fh.file_size), 0) as original_used,
			COUNT(f.id) as file_count,
			COUNT(DISTINCT f.file_hash_id) as unique_count
		FROM files f
		JOIN file_hashes fh ON f.file_hash_id = fh.id
		WHERE f.user_id = $1
	`

	var totalUsed, originalUsed int64
	var fileCount, uniqueCount int
	
	err := s.db.QueryRow(query, userID).Scan(&totalUsed, &originalUsed, &fileCount, &uniqueCount)
	if err != nil {
		return nil, err
	}

	savings := originalUsed - totalUsed
	var savingsPercent float64
	if originalUsed > 0 {
		savingsPercent = float64(savings) / float64(originalUsed) * 100
	}

	return &models.StorageStats{
		TotalStorageUsed:      totalUsed,
		OriginalStorageUsed:   originalUsed,
		StorageSavings:        savings,
		StorageSavingsPercent: savingsPercent,
		FileCount:             fileCount,
		UniqueFileCount:       uniqueCount,
	}, nil
}

// Helper methods

func (s *FileService) checkUserQuota(userID string, additionalSize int64) bool {
	var storageUsed, storageQuota int64
	query := `SELECT storage_used, storage_quota FROM users WHERE id = $1`
	err := s.db.QueryRow(query, userID).Scan(&storageUsed, &storageQuota)
	if err != nil {
		return false
	}
	return storageUsed+additionalSize <= storageQuota
}

func (s *FileService) updateUserStorage(userID string, size int64) error {
	query := `UPDATE users SET storage_used = storage_used + $1 WHERE id = $2`
	_, err := s.db.Exec(query, size, userID)
	return err
}

func (s *FileService) isAllowedMimeType(mimeType string) bool {
	// Add your allowed MIME types here
	allowed := []string{
		"image/jpeg", "image/png", "image/gif", "image/webp",
		"application/pdf", "text/plain", "application/zip",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"video/mp4", "audio/mpeg", "audio/wav",
	}

	for _, allowed := range allowed {
		if strings.Contains(mimeType, allowed) {
			return true
		}
	}
	return true // Allow all for now
}

func (s *FileService) canAccessFile(file *models.File, userID string) bool {
	if file.SharingMode == "public" {
		return true
	}
	if file.UserID == userID {
		return true
	}
	// TODO: Check shared files
	return false
}

func (s *FileService) incrementDownloadCount(fileID string) {
	query := `UPDATE files SET download_count = download_count + 1 WHERE id = $1`
	s.db.Exec(query, fileID)
}