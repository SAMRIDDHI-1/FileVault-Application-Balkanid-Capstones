import React from 'react'
import { XMarkIcon, CheckCircleIcon, ExclamationCircleIcon } from '@heroicons/react/24/outline'
import { formatBytes } from '../../lib/utils'

interface UploadFile {
  id: string
  file: File
  progress: number
  status: 'pending' | 'uploading' | 'completed' | 'error'
  error?: string
  isDuplicate?: boolean
}

interface UploadProgressProps {
  files: UploadFile[]
  onCancel: (fileId: string) => void
  onClear: () => void
  isVisible: boolean
}

export default function UploadProgress({
  files,
  onCancel,
  onClear,
  isVisible,
}: UploadProgressProps) {
  if (!isVisible || files.length === 0) return null

  const completedFiles = files.filter(f => f.status === 'completed').length
  const errorFiles = files.filter(f => f.status === 'error').length
  const uploadingFiles = files.filter(f => f.status === 'uploading').length

  return (
    <div className="fixed bottom-4 right-4 w-96 bg-white rounded-lg shadow-lg border border-gray-200 z-40">
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-gray-200">
        <div>
          <h3 className="text-sm font-medium text-gray-900">
            Uploading {files.length} file{files.length !== 1 ? 's' : ''}
          </h3>
          <p className="text-xs text-gray-500">
            {completedFiles} completed, {errorFiles} failed, {uploadingFiles} in progress
          </p>
        </div>
        <button
          onClick={onClear}
          className="p-1 text-gray-400 hover:text-gray-600 rounded-md"
        >
          <XMarkIcon className="w-4 h-4" />
        </button>
      </div>

      {/* File List */}
      <div className="max-h-64 overflow-y-auto">
        {files.map((uploadFile) => (
          <div key={uploadFile.id} className="px-4 py-3 border-b border-gray-100 last:border-b-0">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center space-x-2 min-w-0 flex-1">
                {/* Status Icon */}
                <div className="flex-shrink-0">
                  {uploadFile.status === 'completed' && (
                    <CheckCircleIcon className="w-4 h-4 text-green-500" />
                  )}
                  {uploadFile.status === 'error' && (
                    <ExclamationCircleIcon className="w-4 h-4 text-red-500" />
                  )}
                  {(uploadFile.status === 'pending' || uploadFile.status === 'uploading') && (
                    <div className="w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin" />
                  )}
                </div>

                {/* File Info */}
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium text-gray-900 truncate">
                    {uploadFile.file.name}
                  </p>
                  <div className="flex items-center space-x-2 text-xs text-gray-500">
                    <span>{formatBytes(uploadFile.file.size)}</span>
                    {uploadFile.isDuplicate && (
                      <span className="px-1.5 py-0.5 bg-yellow-100 text-yellow-800 rounded">
                        Duplicate
                      </span>
                    )}
                  </div>
                </div>
              </div>

              {/* Cancel Button */}
              {(uploadFile.status === 'pending' || uploadFile.status === 'uploading') && (
                <button
                  onClick={() => onCancel(uploadFile.id)}
                  className="p-1 text-gray-400 hover:text-gray-600 rounded-md ml-2"
                >
                  <XMarkIcon className="w-3 h-3" />
                </button>
              )}
            </div>

            {/* Progress Bar */}
            {uploadFile.status === 'uploading' && (
              <div className="w-full bg-gray-200 rounded-full h-1.5">
                <div
                  className="bg-blue-500 h-1.5 rounded-full transition-all duration-300"
                  style={{ width: `${uploadFile.progress}%` }}
                />
              </div>
            )}

            {/* Error Message */}
            {uploadFile.status === 'error' && uploadFile.error && (
              <p className="text-xs text-red-600 mt-1">{uploadFile.error}</p>
            )}

            {/* Success Message */}
            {uploadFile.status === 'completed' && (
              <p className="text-xs text-green-600 mt-1">
                {uploadFile.isDuplicate ? 'File already exists - reference added' : 'Upload completed'}
              </p>
            )}
          </div>
        ))}
      </div>

      {/* Footer */}
      {completedFiles === files.length && files.length > 0 && (
        <div className="px-4 py-3 bg-gray-50 rounded-b-lg">
          <div className="flex items-center justify-between">
            <p className="text-sm text-gray-600">
              All uploads completed
            </p>
            <button
              onClick={onClear}
              className="text-sm text-blue-600 hover:text-blue-700 font-medium"
            >
              Clear
            </button>
          </div>
        </div>
      )}
    </div>
  )
}