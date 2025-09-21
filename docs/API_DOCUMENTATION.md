# API Documentation

## GraphQL API

The backend provides a GraphQL API at `/graphql` with a playground available at `/playground`.

### Authentication

All mutations and most queries require authentication via JWT token in the Authorization header:

```
Authorization: Bearer <token>
```

### Schema Overview

#### Types

##### User
```graphql
type User {
  id: ID!
  email: String!
  name: String!
  role: String!
  storageQuota: Int!
  storageUsed: Int!
  createdAt: String!
  updatedAt: String!
}
```

##### File
```graphql
type File {
  id: ID!
  userId: String!
  fileHashId: String!
  originalName: String!
  displayName: String!
  description: String
  tags: [String!]!
  folderPath: String!
  sharingMode: String!
  downloadCount: Int!
  createdAt: String!
  updatedAt: String!
  fileHash: FileHash
  user: User
}
```

##### FileHash
```graphql
type FileHash {
  id: ID!
  sha256Hash: String!
  filePath: String!
  fileSize: Int!
  mimeType: String!
  referenceCount: Int!
  createdAt: String!
}
```

##### StorageStats
```graphql
type StorageStats {
  totalStorageUsed: Int!
  originalStorageUsed: Int!
  storageSavings: Int!
  storageSavingsPercent: Float!
  fileCount: Int!
  uniqueFileCount: Int!
}
```

### Queries

#### Authentication
```graphql
# Get current user info
query Me {
  me {
    id
    email
    name
    role
    storageQuota
    storageUsed
    createdAt
    updatedAt
  }
}
```

#### Files
```graphql
# Get user's files with optional filtering
query GetFiles($filter: FileFilter, $limit: Int, $offset: Int) {
  files(filter: $filter, limit: $limit, offset: $offset) {
    id
    originalName
    displayName
    description
    tags
    sharingMode
    downloadCount
    createdAt
    fileHash {
      fileSize
      mimeType
      referenceCount
    }
  }
}

# Get single file
query GetFile($id: ID!) {
  file(id: $id) {
    id
    originalName
    displayName
    description
    tags
    sharingMode
    downloadCount
    createdAt
    fileHash {
      fileSize
      mimeType
      filePath
    }
  }
}

# Get storage statistics
query GetStorageStats {
  storageStats {
    totalStorageUsed
    originalStorageUsed
    storageSavings
    storageSavingsPercent
    fileCount
    uniqueFileCount
  }
}
```

#### Admin Queries
```graphql
# Get all users (admin only)
query GetUsers {
  users {
    id
    email
    name
    role
    storageQuota
    storageUsed
    createdAt
  }
}

# Get all files (admin only)
query GetAllFiles($filter: FileFilter, $limit: Int, $offset: Int) {
  allFiles(filter: $filter, limit: $limit, offset: $offset) {
    id
    originalName
    displayName
    sharingMode
    downloadCount
    createdAt
    user {
      name
      email
    }
    fileHash {
      fileSize
      mimeType
    }
  }
}

# Get audit logs (admin only)
query GetAuditLogs($limit: Int, $offset: Int) {
  auditLogs(limit: $limit, offset: $offset) {
    id
    userId
    action
    resourceType
    resourceId
    details
    ipAddress
    userAgent
    createdAt
  }
}
```

### Mutations

#### Authentication
```graphql
# Register new user
mutation Register($input: RegisterInput!) {
  register(input: $input) {
    token
    user {
      id
      email
      name
      role
      storageQuota
      storageUsed
    }
  }
}

# Login
mutation Login($input: LoginInput!) {
  login(input: $input) {
    token
    user {
      id
      email
      name
      role
      storageQuota
      storageUsed
    }
  }
}
```

#### File Management
```graphql
# Delete file
mutation DeleteFile($fileId: ID!) {
  deleteFile(fileId: $fileId)
}

# Update file sharing mode
mutation UpdateFileSharing($fileId: ID!, $sharingMode: String!) {
  updateFileSharing(fileId: $fileId, sharingMode: $sharingMode)
}
```

### Input Types

```graphql
input LoginInput {
  email: String!
  password: String!
}

input RegisterInput {
  email: String!
  password: String!
  name: String!
}

input FileFilter {
  search: String
  mimeTypes: [String!]
  tags: [String!]
  sizeMin: Int
  sizeMax: Int
  dateFrom: String
  dateTo: String
  uploaderId: String
}
```

## REST Endpoints

### File Upload
```
POST /upload
Content-Type: multipart/form-data
Authorization: Bearer <token>

Form fields:
- files: File(s) to upload
- description: Optional file description
- tags[]: Optional array of tags
```

Response:
```json
{
  "message": "files uploaded successfully",
  "files": [
    {
      "id": "uuid",
      "name": "filename.ext",
      "size": 1024,
      "mimeType": "image/png",
      "hash": "sha256hash",
      "isDupe": false
    }
  ]
}
```

### File Download
```
GET /download/:fileId
Authorization: Bearer <token> (if private file)
```

Returns the file content with appropriate headers.

### Health Check
```
GET /health
```

Response:
```json
{
  "status": "healthy"
}
```

## Rate Limiting

API endpoints are rate-limited based on user ID (or IP for unauthenticated requests):

- Default: 2 requests per second
- Configurable via environment variables
- Returns 429 status when exceeded

## Error Handling

### GraphQL Errors
```json
{
  "errors": [
    {
      "message": "Error description",
      "locations": [...],
      "path": [...]
    }
  ]
}
```

### REST Errors
```json
{
  "error": "Error description"
}
```

### Common Error Codes

- 400: Bad Request (invalid input)
- 401: Unauthorized (missing/invalid token)
- 403: Forbidden (insufficient permissions)
- 404: Not Found
- 413: Payload Too Large (file size exceeded)
- 429: Too Many Requests (rate limit exceeded)
- 500: Internal Server Error

## Authentication Flow

1. Register or login to receive JWT token
2. Include token in Authorization header for protected endpoints
3. Token expires after 7 days (configurable)
4. Refresh by re-authenticating

## File Upload Process

1. Client selects files
2. Frontend validates file types and sizes
3. POST to /upload with multipart form data
4. Backend calculates SHA-256 hash
5. Check for existing hash (deduplication)
6. Store file if new, increment reference count if existing
7. Update user storage quota
8. Return success response with file metadata

## Deduplication Logic

- Files are hashed using SHA-256
- Identical files share same physical storage
- Reference counting tracks usage
- Storage savings calculated and reported
- Physical file deleted only when reference count reaches zero