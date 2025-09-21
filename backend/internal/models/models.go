package models

import (
	"time"
	"github.com/lib/pq"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Name         string    `json:"name" db:"name"`
	Role         string    `json:"role" db:"role"`
	StorageQuota int64     `json:"storageQuota" db:"storage_quota"`
	StorageUsed  int64     `json:"storageUsed" db:"storage_used"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

// FileHash represents a unique file hash for deduplication
type FileHash struct {
	ID             string    `json:"id" db:"id"`
	SHA256Hash     string    `json:"sha256Hash" db:"sha256_hash"`
	FilePath       string    `json:"filePath" db:"file_path"`
	FileSize       int64     `json:"fileSize" db:"file_size"`
	MimeType       string    `json:"mimeType" db:"mime_type"`
	ReferenceCount int       `json:"referenceCount" db:"reference_count"`
	CreatedAt      time.Time `json:"createdAt" db:"created_at"`
}

// File represents a file in the system
type File struct {
	ID           string         `json:"id" db:"id"`
	UserID       string         `json:"userId" db:"user_id"`
	FileHashID   string         `json:"fileHashId" db:"file_hash_id"`
	OriginalName string         `json:"originalName" db:"original_name"`
	DisplayName  string         `json:"displayName" db:"display_name"`
	Description  *string        `json:"description" db:"description"`
	Tags         pq.StringArray `json:"tags" db:"tags"`
	FolderPath   string         `json:"folderPath" db:"folder_path"`
	SharingMode  string         `json:"sharingMode" db:"sharing_mode"`
	DownloadCount int           `json:"downloadCount" db:"download_count"`
	CreatedAt    time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time      `json:"updatedAt" db:"updated_at"`
	
	// Joined fields
	FileHash *FileHash `json:"fileHash,omitempty"`
	User     *User     `json:"user,omitempty"`
}

// FileShare represents a file sharing relationship
type FileShare struct {
	ID               string    `json:"id" db:"id"`
	FileID           string    `json:"fileId" db:"file_id"`
	SharedWithUserID string    `json:"sharedWithUserId" db:"shared_with_user_id"`
	SharedByUserID   string    `json:"sharedByUserId" db:"shared_by_user_id"`
	Permission       string    `json:"permission" db:"permission"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           string                 `json:"id" db:"id"`
	UserID       *string                `json:"userId" db:"user_id"`
	Action       string                 `json:"action" db:"action"`
	ResourceType string                 `json:"resourceType" db:"resource_type"`
	ResourceID   *string                `json:"resourceId" db:"resource_id"`
	Details      map[string]interface{} `json:"details" db:"details"`
	IPAddress    *string                `json:"ipAddress" db:"ip_address"`
	UserAgent    *string                `json:"userAgent" db:"user_agent"`
	CreatedAt    time.Time              `json:"createdAt" db:"created_at"`
}

// Folder represents a folder in the system
type Folder struct {
	ID               string    `json:"id" db:"id"`
	UserID           string    `json:"userId" db:"user_id"`
	Name             string    `json:"name" db:"name"`
	Path             string    `json:"path" db:"path"`
	ParentFolderID   *string   `json:"parentFolderId" db:"parent_folder_id"`
	CreatedAt        time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time `json:"updatedAt" db:"updated_at"`
}

// StorageStats represents storage statistics
type StorageStats struct {
	TotalStorageUsed     int64 `json:"totalStorageUsed"`
	OriginalStorageUsed  int64 `json:"originalStorageUsed"`
	StorageSavings       int64 `json:"storageSavings"`
	StorageSavingsPercent float64 `json:"storageSavingsPercent"`
	FileCount            int   `json:"fileCount"`
	UniqueFileCount      int   `json:"uniqueFileCount"`
}

// LoginInput represents login input
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterInput represents registration input
type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// AuthPayload represents authentication response
type AuthPayload struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

// FileFilter represents file filtering options
type FileFilter struct {
	Search     *string   `json:"search"`
	MimeTypes  []string  `json:"mimeTypes"`
	Tags       []string  `json:"tags"`
	SizeMin    *int64    `json:"sizeMin"`
	SizeMax    *int64    `json:"sizeMax"`
	DateFrom   *time.Time `json:"dateFrom"`
	DateTo     *time.Time `json:"dateTo"`
	UploaderID *string   `json:"uploaderId"`
}