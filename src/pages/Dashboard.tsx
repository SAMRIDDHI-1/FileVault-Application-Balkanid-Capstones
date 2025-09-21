import React from 'react';
import { useQuery } from '@apollo/client';
import { useAuth } from '../context/AuthContext';
import { GET_STORAGE_STATS_QUERY, GET_FILES_QUERY } from '../graphql/files';
import { LoadingSpinner } from '../component/ui/LoadingSpinner';
import { 
  CloudArrowUpIcon, 
  FolderIcon, 
  ChartBarIcon, 
  DocumentIcon,
  ArrowUpIcon,
  ArrowDownIcon
} from '@heroicons/react/24/outline';

export const Dashboard: React.FC = () => {
  const { user } = useAuth();
  const { data: statsData, loading: statsLoading } = useQuery(GET_STORAGE_STATS_QUERY);
  const { data: filesData, loading: filesLoading } = useQuery(GET_FILES_QUERY, {
    variables: { limit: 5, offset: 0 },
  });

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const getMimeTypeIcon = (mimeType: string) => {
    if (mimeType.startsWith('image/')) return '🖼️';
    if (mimeType.startsWith('video/')) return '🎥';
    if (mimeType.startsWith('audio/')) return '🎵';
    if (mimeType === 'application/pdf') return '📄';
    if (mimeType.includes('document')) return '📝';
    if (mimeType.includes('spreadsheet')) return '📊';
    return '📄';
  };

  if (statsLoading || filesLoading) {
    return <LoadingSpinner className="py-12" />;
  }

  const stats = statsData?.storageStats;
  const recentFiles = filesData?.files || [];

  return (
    <div className="space-y-8">
      {/* Welcome Section */}
      <div className="bg-white overflow-hidden shadow rounded-lg">
        <div className="px-4 py-5 sm:p-6">
          <h1 className="text-2xl font-bold text-gray-900">
            Welcome back, {user?.name}!
          </h1>
          <p className="mt-1 text-sm text-gray-500">
            Here's what's happening with your files today.
          </p>
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        {/* Storage Used */}
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <ChartBarIcon className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Storage Used
                  </dt>
                  <dd className="text-lg font-medium text-gray-900">
                    {stats ? formatBytes(stats.totalStorageUsed) : '0 Bytes'}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        {/* Files Count */}
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <DocumentIcon className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Total Files
                  </dt>
                  <dd className="text-lg font-medium text-gray-900">
                    {stats?.fileCount || 0}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        {/* Storage Savings */}
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <ArrowDownIcon className="h-6 w-6 text-green-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Storage Savings
                  </dt>
                  <dd className="text-lg font-medium text-gray-900">
                    {stats ? formatBytes(stats.storageSavings) : '0 Bytes'}
                  </dd>
                  <dd className="text-sm text-green-600">
                    {stats?.storageSavingsPercent?.toFixed(1) || 0}% saved
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        {/* Unique Files */}
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <FolderIcon className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">
                    Unique Files
                  </dt>
                  <dd className="text-lg font-medium text-gray-900">
                    {stats?.uniqueFileCount || 0}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Storage Usage Bar */}
      <div className="bg-white overflow-hidden shadow rounded-lg">
        <div className="px-4 py-5 sm:p-6">
          <h3 className="text-lg leading-6 font-medium text-gray-900 mb-4">
            Storage Quota
          </h3>
          <div className="w-full bg-gray-200 rounded-full h-2">
            <div
              className="bg-indigo-600 h-2 rounded-full transition-all duration-300"
              style={{
                width: `${Math.min((user?.storageUsed || 0) / (user?.storageQuota || 1) * 100, 100)}%`
              }}
            ></div>
          </div>
          <div className="flex justify-between text-sm text-gray-500 mt-2">
            <span>{formatBytes(user?.storageUsed || 0)} used</span>
            <span>{formatBytes(user?.storageQuota || 0)} total</span>
          </div>
        </div>
      </div>

      {/* Recent Files */}
      <div className="bg-white shadow overflow-hidden sm:rounded-md">
        <div className="px-4 py-5 sm:px-6">
          <h3 className="text-lg leading-6 font-medium text-gray-900">
            Recent Files
          </h3>
          <p className="mt-1 max-w-2xl text-sm text-gray-500">
            Your most recently uploaded files
          </p>
        </div>
        <ul className="divide-y divide-gray-200">
          {recentFiles.length === 0 ? (
            <li className="px-4 py-4 text-center text-gray-500">
              <CloudArrowUpIcon className="mx-auto h-12 w-12 text-gray-400" />
              <h3 className="mt-2 text-sm font-medium text-gray-900">No files</h3>
              <p className="mt-1 text-sm text-gray-500">
                Get started by uploading your first file.
              </p>
            </li>
          ) : (
            recentFiles.map((file: any) => (
              <li key={file.id} className="px-4 py-4 flex items-center justify-between">
                <div className="flex items-center">
                  <div className="text-2xl mr-3">
                    {getMimeTypeIcon(file.fileHash?.mimeType || '')}
                  </div>
                  <div>
                    <p className="text-sm font-medium text-gray-900">
                      {file.displayName}
                    </p>
                    <p className="text-sm text-gray-500">
                      {formatBytes(file.fileHash?.fileSize || 0)} • {formatDate(file.createdAt)}
                    </p>
                  </div>
                </div>
                <div className="flex items-center space-x-2">
                  {file.fileHash?.referenceCount > 1 && (
                    <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                      Deduplicated
                    </span>
                  )}
                  <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                    file.sharingMode === 'public' 
                      ? 'bg-blue-100 text-blue-800'
                      : 'bg-gray-100 text-gray-800'
                  }`}>
                    {file.sharingMode}
                  </span>
                </div>
              </li>
            ))
          )}
        </ul>
      </div>
    </div>
  );
};