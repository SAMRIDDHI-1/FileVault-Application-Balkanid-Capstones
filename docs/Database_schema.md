# Database Schema

## Overview

The FileVault application uses PostgreSQL with the following core tables for managing users, files, and deduplication.

## Tables

### users
Stores user account information and storage quotas.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    storage_quota BIGINT NOT NULL DEFAULT 10485760,
    storage_used BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Columns:**
- `id`: Unique user identifier (UUID)
- `email`: User's email address (unique)
- `password_hash`: Bcrypt hashed password
- `name`: User's display name
- `role`: User role ('user' or 'admin')
- `storage_quota`: Maximum storage allowed in bytes
- `storage_used`: Current storage used in bytes
- `created_at`: Account creation timestamp
- `updated_at`: Last update timestamp

**Indexes:**
- Primary key on `id`
- Unique index on `email`
- Index on `role` for admin queries

### file_hashes
Stores unique file content information for deduplication.

```sql
CREATE TABLE file_hashes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sha256_hash VARCHAR(64) UNIQUE NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    reference_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Columns:**
- `id`: Unique hash record identifier
- `sha256_hash`: SHA-256 hash of file content (unique)
- `file_path`: Physical file path on disk
- `file_size`: File size in bytes
- `mime_type`: MIME type of the file
- `reference_count`: Number of files referencing this hash
- `created_at`: Creation timestamp

**Indexes:**
- Primary key on `id`
- Unique index on `sha256_hash` for deduplication lookups

### files
Stores file metadata and references to physical files.

```sql
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    file_hash_id UUID NOT NULL REFERENCES file_hashes(id) ON DELETE CASCADE,
    original_name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    description TEXT,
    tags TEXT[],
    folder_path VARCHAR(500) DEFAULT '',
    sharing_mode VARCHAR(20) NOT NULL DEFAULT 'private',
    download_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Columns:**
- `id`: Unique file record identifier
- `user_id`: Owner of the file (FK to users)
- `file_hash_id`: Reference to file content (FK to file_hashes)
- `original_name`: Original filename from upload
- `display_name`: User-customizable display name
- `description`: Optional file description
- `tags`: Array of user-defined tags
- `folder_path`: Virtual folder path
- `sharing_mode`: 'private', 'public', or 'shared'
- `download_count`: Number of times downloaded
- `created_at`: Upload timestamp
- `updated_at`: Last modification timestamp

**Indexes:**
- Primary key on `id`
- Index on `user_id` for user queries
- Index on `file_hash_id` for joining
- Index on `sharing_mode` for public file queries
- GIN index on `tags` for tag searches
- Index on `created_at` for chronological queries

### file_shares
Manages file sharing with specific users.

```sql
CREATE TABLE file_shares (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    shared_with_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shared_by_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission VARCHAR(20) NOT NULL DEFAULT 'read',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(file_id, shared_with_user_id)
);
```

**Columns:**
- `id`: Unique share record identifier
- `file_id`: File being shared (FK to files)
- `shared_with_user_id`: User receiving access (FK to users)
- `shared_by_user_id`: User granting access (FK to users)
- `permission`: Access level ('read' or 'write')
- `created_at`: Share creation timestamp

**Indexes:**
- Primary key on `id`
- Index on `file_id` for file share queries
- Index on `shared_with_user_id` for user access queries
- Unique constraint on (`file_id`, `shared_with_user_id`)

### audit_logs
Records system activities for security and compliance.

```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(50) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    details JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Columns:**
- `id`: Unique log entry identifier
- `user_id`: User performing action (nullable for system actions)
- `action`: Action performed ('upload', 'download', 'delete', etc.)
- `resource_type`: Type of resource ('file', 'folder', 'user')
- `resource_id`: ID of affected resource
- `details`: Additional action details as JSON
- `ip_address`: Client IP address
- `user_agent`: Client user agent string
- `created_at`: Action timestamp

**Indexes:**
- Primary key on `id`
- Index on `user_id` for user activity queries
- Index on `created_at` for chronological queries

### folders
Optional folder organization (bonus feature).

```sql
CREATE TABLE folders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    path VARCHAR(500) NOT NULL,
    parent_folder_id UUID REFERENCES folders(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, path)
);
```

**Columns:**
- `id`: Unique folder identifier
- `user_id`: Folder owner (FK to users)
- `name`: Folder display name
- `path`: Full folder path
- `parent_folder_id`: Parent folder (FK to folders, nullable for root)
- `created_at`: Creation timestamp
- `updated_at`: Last modification timestamp

**Indexes:**
- Primary key on `id`
- Index on `user_id` for user folder queries
- Index on `parent_folder_id` for hierarchy queries
- Unique constraint on (`user_id`, `path`)

## Relationships

### One-to-Many Relationships
- `users` → `files` (one user has many files)
- `users` → `folders` (one user has many folders)
- `file_hashes` → `files` (one hash can have many file references)
- `folders` → `folders` (parent-child relationship)

### Many-to-Many Relationships
- `users` ↔ `files` (via `file_shares` for sharing)

## Data Integrity

### Foreign Key Constraints
- All foreign keys have appropriate CASCADE or SET NULL actions
- Files are deleted when users are deleted
- File hashes are protected while referenced
- Shares are deleted when files or users are deleted

### Check Constraints
- Storage quotas and usage must be non-negative
- Reference counts must be non-negative
- Sharing modes limited to valid values

### Triggers
- Automatic `updated_at` timestamp updates
- Storage quota enforcement
- Reference count maintenance

## Deduplication Logic

1. **File Upload Process:**
   - Calculate SHA-256 hash of file content
   - Check if hash exists in `file_hashes`
   - If exists: increment `reference_count`, create `files` record
   - If new: store physical file, create `file_hashes` and `files` records

2. **File Deletion Process:**
   - Delete `files` record
   - Decrement `reference_count` in `file_hashes`
   - If `reference_count` reaches 0: delete physical file and `file_hashes` record

3. **Storage Calculation:**
   - User storage = sum of unique file sizes (not total references)
   - Storage savings = original total - actual storage used

## Indexing Strategy

### Performance Indexes
- B-tree indexes on frequently queried columns
- GIN indexes for array and JSON columns
- Partial indexes for specific query patterns

### Query Patterns
- User file listings: indexed by `user_id`
- File searches: indexed by `tags`, `created_at`
- Deduplication: indexed by `sha256_hash`
- Admin queries: role-based and cross-user indexes

## Backup and Recovery

### Regular Backups
```sql
-- Full database backup
pg_dump -U filevault_user -h localhost filevault > backup_$(date +%Y%m%d).sql

-- Schema-only backup
pg_dump -U filevault_user -h localhost -s filevault > schema.sql
```

### Point-in-Time Recovery
- WAL archiving enabled for transaction log replay
- Base backups with incremental WAL file archives

## Security Considerations

### Row Level Security (RLS)
- Users can only access their own files by default
- Admin users have elevated access through application logic
- Public files accessible to all users

### Data Encryption
- Passwords hashed with bcrypt
- File content stored on encrypted filesystem
- Database connections use SSL/TLS

### Audit Trail
- All file operations logged in `audit_logs`
- IP address and user agent tracking
- Immutable log entries for compliance

## Monitoring and Maintenance

### Key Metrics
- Storage utilization per user
- File deduplication efficiency
- Query performance statistics
- Reference count integrity

### Regular Maintenance
- VACUUM and ANALYZE operations
- Index usage analysis
- Orphaned file cleanup
- Log rotation and archival

## Migration Strategy

### Schema Migrations
- Sequential numbered migrations
- Rollback procedures for each migration
- Data integrity checks post-migration

### Version Control
- All schema changes tracked in version control
- Migration scripts tested on staging environment
- Automated deployment pipelines

This schema provides a robust foundation for the FileVault application with efficient deduplication, comprehensive auditing, and scalable architecture.