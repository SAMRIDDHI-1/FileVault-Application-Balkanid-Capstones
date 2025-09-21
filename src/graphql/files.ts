import { gql } from '@apollo/client';

export const GET_FILES_QUERY = gql`
  query GetFiles($filter: FileFilter, $limit: Int, $offset: Int) {
    files(filter: $filter, limit: $limit, offset: $offset) {
      id
      userId
      originalName
      displayName
      description
      tags
      folderPath
      sharingMode
      downloadCount
      createdAt
      updatedAt
      fileHash {
        id
        sha256Hash
        fileSize
        mimeType
        referenceCount
        createdAt
      }
    }
  }
`;

export const GET_FILE_QUERY = gql`
  query GetFile($id: ID!) {
    file(id: $id) {
      id
      userId
      originalName
      displayName
      description
      tags
      folderPath
      sharingMode
      downloadCount
      createdAt
      updatedAt
      fileHash {
        id
        sha256Hash
        filePath
        fileSize
        mimeType
        referenceCount
        createdAt
      }
    }
  }
`;

export const DELETE_FILE_MUTATION = gql`
  mutation DeleteFile($fileId: ID!) {
    deleteFile(fileId: $fileId)
  }
`;

export const UPDATE_FILE_SHARING_MUTATION = gql`
  mutation UpdateFileSharing($fileId: ID!, $sharingMode: String!) {
    updateFileSharing(fileId: $fileId, sharingMode: $sharingMode)
  }
`;

export const GET_STORAGE_STATS_QUERY = gql`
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
`;

export const GET_ALL_FILES_QUERY = gql`
  query GetAllFiles($filter: FileFilter, $limit: Int, $offset: Int) {
    allFiles(filter: $filter, limit: $limit, offset: $offset) {
      id
      userId
      originalName
      displayName
      description
      tags
      folderPath
      sharingMode
      downloadCount
      createdAt
      updatedAt
      fileHash {
        id
        sha256Hash
        fileSize
        mimeType
        referenceCount
        createdAt
      }
      user {
        id
        email
        name
      }
    }
  }
`;

export const GET_USERS_QUERY = gql`
  query GetUsers {
    users {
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
`;

export const GET_AUDIT_LOGS_QUERY = gql`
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
`;