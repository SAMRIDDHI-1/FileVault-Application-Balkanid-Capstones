import React, { useState } from 'react'
import { XMarkIcon, ArrowDownTrayIcon, ShareIcon } from '@heroicons/react/24/outline'
import { formatBytes, formatDate, getFileIcon } from '../../lib/utils'

interface FilePreviewProps {
  file: {
    id: string
    displayName: string
    originalName: string
    description?: string
    tags: string[]
    sharingMode: string
    downloadCount: number
    createdAt: string
    updatedAt: string
    fileHash: {
      fileSize: number
      mimeType: string
      sha256Hash: string
      referenceCount: number
    }
    user?: {
      firstName: string
      lastName: string
      email: string
    }
  }
  isOpen: boolean
  onClose: () => void
  onDownload: (fileId: string, filename: string) => void
  onShare?: (fileId: string) => void
}

export default function FilePreview({
  file,
  isOpen,
  onClose,
  onDownload,
  onShare,
}: FilePreviewProps) {
  const [imageError, setImageError] = useState(false)

  if (!isOpen) return null

  const canPreview = file.fileHash.mimeType.startsWith('image/') || 
                    file.fileHash.mimeType === 'application/pdf' ||
                    file.fileHash.mimeType.startsWith('text/')

  const getPreviewUrl = () => {
    return `${import.meta.env.VITE_API_URL}/preview/${file.id}`
  }

  const renderPreview = () => {
    if (file.fileHash.mimeType.startsWith('image/') && !imageError) {
      return (
        <div className="flex items-center justify-center bg-gray-50 rounded-lg p-4">
          <img
            src={getPreviewUrl()}
            alt={file.displayName}
            className="max-w-full max-h-96 object-contain rounded-lg shadow-sm"
            onError={() => setImageError(true)}
          />
        </div>
      )
    }

    if (file.fileHash.mimeType === 'application/pdf') {
      return (
        <div className="bg-gray-50 rounded-lg p-4">
          <iframe
            src={`${getPreviewUrl()}#toolbar=0`}
            className="w-full h-96 rounded-lg"
            title={file.displayName}
          />
        </div>
      )
    }

    if (file.fileHash.mimeType.startsWith('text/')) {
      return (
        <div className="bg-gray-50 rounded-lg p-4">
          <iframe
            src={getPreviewUrl()}
            className="w-full h-96 rounded-lg border"
            title={file.displayName}
          />
        </div>
      )
    }

    // Fallback for non-previewable files
    return (
      <div className="flex flex-col items-center justify-center bg-gray-50 rounded-lg p-8">
        <div className="text-6xl mb-4">
          {getFileIcon(file.fileHash.mimeType)}
        </div>
        <p className="text-gray-500 text-center">
          Preview not available for this file type
        </p>
        <button
          onClick={() => onDownload(file.id, file.displayName)}
          className="mt-4 btn-primary"
        >
          <ArrowDownTrayIcon className="w-4 h-4 mr-2" />
          Download to View
        </button>
      </div>
    )
  }

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        {/* Background overlay */}
        <div
          className="fixed inset-0 transition-opacity bg-gray-500 bg-opacity-75"
          onClick={onClose}
        />

        {/* Modal panel */}
        <div className="inline-block w-full max-w-4xl my-8 overflow-hidden text-left align-middle transition-all transform bg-white shadow-xl rounded-lg">
          {/* Header */}
          <div className="flex items-center justify-between px-6 py-4 border-b border-gray-200">
            <div className="flex items-center space-x-3">
              <div className="text-2xl">
                {getFileIcon(file.fileHash.mimeType)}
              </div>
              <div>
                <h3 className="text-lg font-medium text-gray-900">
                  {file.displayName}
                </h3>
                <p className="text-sm text-gray-500">
                  {formatBytes(file.fileHash.fileSize)} • {formatDate(file.createdAt)}
                </p>
              </div>
            </div>
            <div className="flex items-center space-x-2">
              <button
                onClick={() => onDownload(file.id, file.displayName)}
                className="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
                title="Download"
              >
                <ArrowDownTrayIcon className="w-5 h-5" />
              </button>
              {onShare && (
                <button
                  onClick={() => onShare(file.id)}
                  className="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
                  title="Share"
                >
                  <ShareIcon className="w-5 h-5" />
                </button>
              )}
              <button
                onClick={onClose}
                className="p-2 text-gray-400 hover:text-gray-600 rounded-md hover:bg-gray-100"
              >
                <XMarkIcon className="w-5 h-5" />
              </button>
            </div>
          </div>

          {/* Content */}
          <div className="px-6 py-4">
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
              {/* Preview */}
              <div className="lg:col-span-2">
                {renderPreview()}
              </div>

              {/* File Details */}
              <div className="space-y-6">
                {/* Basic Info */}
                <div>
                  <h4 className="text-sm font-medium text-gray-900 mb-3">File Details</h4>
                  <dl className="space-y-2">
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Original Name</dt>
                      <dd className="text-sm text-gray-900">{file.originalName}</dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Size</dt>
                      <dd className="text-sm text-gray-900">
                        {formatBytes(file.fileHash.fileSize)}
                      </dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Type</dt>
                      <dd className="text-sm text-gray-900">{file.fileHash.mimeType}</dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Sharing</dt>
                      <dd>
                        <span className={`inline-flex px-2 py-1 text-xs font-medium rounded-full ${
                          file.sharingMode === 'public' 
                            ? 'bg-blue-100 text-blue-800'
                            : 'bg-gray-100 text-gray-800'
                        }`}>
                          {file.sharingMode}
                        </span>
                      </dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Downloads</dt>
                      <dd className="text-sm text-gray-900">{file.downloadCount}</dd>
                    </div>
                  </dl>
                </div>

                {/* Uploader Info */}
                {file.user && (
                  <div>
                    <h4 className="text-sm font-medium text-gray-900 mb-3">Uploaded By</h4>
                    <div className="flex items-center space-x-3">
                      <div className="w-8 h-8 bg-gray-300 rounded-full flex items-center justify-center">
                        <span className="text-xs font-medium text-gray-700">
                          {file.user.firstName.charAt(0)}{file.user.lastName.charAt(0)}
                        </span>
                      </div>
                      <div>
                        <p className="text-sm font-medium text-gray-900">
                          {file.user.firstName} {file.user.lastName}
                        </p>
                        <p className="text-xs text-gray-500">{file.user.email}</p>
                      </div>
                    </div>
                  </div>
                )}

                {/* Description */}
                {file.description && (
                  <div>
                    <h4 className="text-sm font-medium text-gray-900 mb-3">Description</h4>
                    <p className="text-sm text-gray-600">{file.description}</p>
                  </div>
                )}

                {/* Tags */}
                {file.tags && file.tags.length > 0 && (
                  <div>
                    <h4 className="text-sm font-medium text-gray-900 mb-3">Tags</h4>
                    <div className="flex flex-wrap gap-2">
                      {file.tags.map((tag, index) => (
                        <span
                          key={index}
                          className="inline-flex px-2 py-1 text-xs font-medium bg-gray-100 text-gray-800 rounded-md"
                        >
                          {tag}
                        </span>
                      ))}
                    </div>
                  </div>
                )}

                {/* Deduplication Info */}
                {file.fileHash.referenceCount > 1 && (
                  <div>
                    <h4 className="text-sm font-medium text-gray-900 mb-3">Deduplication</h4>
                    <div className="bg-green-50 border border-green-200 rounded-md p-3">
                      <p className="text-sm text-green-800">
                        This file is shared with {file.fileHash.referenceCount - 1} other{' '}
                        {file.fileHash.referenceCount - 1 === 1 ? 'user' : 'users'}, saving storage space.
                      </p>
                    </div>
                  </div>
                )}

                {/* Timestamps */}
                <div>
                  <h4 className="text-sm font-medium text-gray-900 mb-3">Timestamps</h4>
                  <dl className="space-y-2">
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Created</dt>
                      <dd className="text-sm text-gray-900">{formatDate(file.createdAt)}</dd>
                    </div>
                    <div>
                      <dt className="text-xs font-medium text-gray-500">Modified</dt>
                      <dd className="text-sm text-gray-900">{formatDate(file.updatedAt)}</dd>
                    </div>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}