import React, { useState } from 'react'
import { FunnelIcon, XMarkIcon } from '@heroicons/react/24/outline'

interface FilterOptions {
  search?: string
  mimeTypes?: string[]
  tags?: string[]
  sizeMin?: number
  sizeMax?: number
  dateFrom?: string
  dateTo?: string
  uploaderId?: string
}

interface SearchFiltersProps {
  filters: FilterOptions
  onFiltersChange: (filters: FilterOptions) => void
  isOpen: boolean
  onToggle: () => void
}

const MIME_TYPE_OPTIONS = [
  { value: 'image/', label: 'Images' },
  { value: 'video/', label: 'Videos' },
  { value: 'audio/', label: 'Audio' },
  { value: 'application/pdf', label: 'PDF Documents' },
  { value: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document', label: 'Word Documents' },
  { value: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', label: 'Excel Spreadsheets' },
  { value: 'text/', label: 'Text Files' },
  { value: 'application/zip', label: 'Archives' },
]

const SIZE_OPTIONS = [
  { label: 'Less than 1MB', min: 0, max: 1024 * 1024 },
  { label: '1MB - 10MB', min: 1024 * 1024, max: 10 * 1024 * 1024 },
  { label: '10MB - 100MB', min: 10 * 1024 * 1024, max: 100 * 1024 * 1024 },
  { label: 'More than 100MB', min: 100 * 1024 * 1024, max: undefined },
]

export default function SearchFilters({
  filters,
  onFiltersChange,
  isOpen,
  onToggle,
}: SearchFiltersProps) {
  const [localFilters, setLocalFilters] = useState<FilterOptions>(filters)

  const handleFilterChange = (key: keyof FilterOptions, value: any) => {
    const newFilters = { ...localFilters, [key]: value }
    setLocalFilters(newFilters)
    onFiltersChange(newFilters)
  }

  const handleMimeTypeToggle = (mimeType: string) => {
    const currentTypes = localFilters.mimeTypes || []
    const newTypes = currentTypes.includes(mimeType)
      ? currentTypes.filter(type => type !== mimeType)
      : [...currentTypes, mimeType]
    
    handleFilterChange('mimeTypes', newTypes.length > 0 ? newTypes : undefined)
  }

  const handleSizeRangeSelect = (min?: number, max?: number) => {
    handleFilterChange('sizeMin', min)
    handleFilterChange('sizeMax', max)
  }

  const clearFilters = () => {
    const clearedFilters: FilterOptions = { search: filters.search }
    setLocalFilters(clearedFilters)
    onFiltersChange(clearedFilters)
  }

  const hasActiveFilters = Object.keys(filters).some(key => 
    key !== 'search' && filters[key as keyof FilterOptions] !== undefined
  )

  return (
    <div className="relative">
      {/* Filter Toggle Button */}
      <button
        onClick={onToggle}
        className={`inline-flex items-center px-4 py-2 border rounded-md shadow-sm bg-white text-sm font-medium focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 ${
          hasActiveFilters
            ? 'border-primary-300 text-primary-700'
            : 'border-gray-300 text-gray-700 hover:bg-gray-50'
        }`}
      >
        <FunnelIcon className="w-4 h-4 mr-2" />
        Filters
        {hasActiveFilters && (
          <span className="ml-2 inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-primary-100 text-primary-800">
            Active
          </span>
        )}
      </button>

      {/* Filter Panel */}
      {isOpen && (
        <div className="absolute top-full left-0 mt-2 w-80 bg-white rounded-lg shadow-lg border border-gray-200 z-30">
          <div className="p-4">
            {/* Header */}
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-lg font-medium text-gray-900">Filters</h3>
              <div className="flex items-center space-x-2">
                {hasActiveFilters && (
                  <button
                    onClick={clearFilters}
                    className="text-sm text-gray-500 hover:text-gray-700"
                  >
                    Clear all
                  </button>
                )}
                <button
                  onClick={onToggle}
                  className="p-1 text-gray-400 hover:text-gray-600 rounded-md"
                >
                  <XMarkIcon className="w-4 h-4" />
                </button>
              </div>
            </div>

            <div className="space-y-6">
              {/* File Types */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  File Types
                </label>
                <div className="space-y-2">
                  {MIME_TYPE_OPTIONS.map((option) => (
                    <label key={option.value} className="flex items-center">
                      <input
                        type="checkbox"
                        checked={(localFilters.mimeTypes || []).includes(option.value)}
                        onChange={() => handleMimeTypeToggle(option.value)}
                        className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                      />
                      <span className="ml-2 text-sm text-gray-700">{option.label}</span>
                    </label>
                  ))}
                </div>
              </div>

              {/* File Size */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  File Size
                </label>
                <div className="space-y-2">
                  {SIZE_OPTIONS.map((option, index) => (
                    <label key={index} className="flex items-center">
                      <input
                        type="radio"
                        name="sizeRange"
                        checked={
                          localFilters.sizeMin === option.min &&
                          localFilters.sizeMax === option.max
                        }
                        onChange={() => handleSizeRangeSelect(option.min, option.max)}
                        className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300"
                      />
                      <span className="ml-2 text-sm text-gray-700">{option.label}</span>
                    </label>
                  ))}
                </div>
              </div>

              {/* Date Range */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Upload Date
                </label>
                <div className="grid grid-cols-2 gap-2">
                  <div>
                    <label className="block text-xs text-gray-500 mb-1">From</label>
                    <input
                      type="date"
                      value={localFilters.dateFrom || ''}
                      onChange={(e) => handleFilterChange('dateFrom', e.target.value || undefined)}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 text-sm"
                    />
                  </div>
                  <div>
                    <label className="block text-xs text-gray-500 mb-1">To</label>
                    <input
                      type="date"
                      value={localFilters.dateTo || ''}
                      onChange={(e) => handleFilterChange('dateTo', e.target.value || undefined)}
                      className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 text-sm"
                    />
                  </div>
                </div>
              </div>

              {/* Tags */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Tags
                </label>
                <input
                  type="text"
                  placeholder="Enter tags separated by commas"
                  value={(localFilters.tags || []).join(', ')}
                  onChange={(e) => {
                    const tags = e.target.value
                      .split(',')
                      .map(tag => tag.trim())
                      .filter(tag => tag.length > 0)
                    handleFilterChange('tags', tags.length > 0 ? tags : undefined)
                  }}
                  className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 text-sm"
                />
                <p className="text-xs text-gray-500 mt-1">
                  Separate multiple tags with commas
                </p>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}