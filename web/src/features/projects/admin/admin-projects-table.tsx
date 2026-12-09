/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import type { PaginationState } from '@tanstack/react-table'
import { Search } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTablePage, useDataTable } from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

import {
  PROJECT_DEVELOPMENT_STATUS_OPTIONS,
  PROJECT_PUBLICATION_STATUS_OPTIONS,
  PROJECTS_DEFAULT_PAGE_SIZE,
} from '../constants'
import {
  useProjectAdminCategoriesQuery,
  useProjectAdminProjectsQuery,
} from '../hooks/use-projects-query'
import type {
  ProjectDevelopmentStatus,
  ProjectPublicationStatus,
} from '../types'
import { useAdminProjectColumns } from './admin-project-columns'

export function AdminProjectsTable() {
  const { t } = useTranslation()
  const columns = useAdminProjectColumns()
  const categoriesQuery = useProjectAdminCategoriesQuery()
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [publication, setPublication] = useState<ProjectPublicationStatus>()
  const [development, setDevelopment] = useState<ProjectDevelopmentStatus>()
  const [categoryId, setCategoryId] = useState<number>()
  const [pagination, setPagination] = useState<PaginationState>({
    pageIndex: 0,
    pageSize: PROJECTS_DEFAULT_PAGE_SIZE,
  })
  const query = useProjectAdminProjectsQuery({
    search,
    publication_status: publication,
    development_status: development,
    category_id: categoryId,
    p: pagination.pageIndex + 1,
    page_size: pagination.pageSize,
  })
  const publicationLabel = publication
    ? t(
        PROJECT_PUBLICATION_STATUS_OPTIONS.find(
          (option) => option.value === publication
        )?.labelKey ?? ''
      )
    : t('All visibility')
  const developmentLabel = development
    ? t(
        PROJECT_DEVELOPMENT_STATUS_OPTIONS.find(
          (option) => option.value === development
        )?.labelKey ?? ''
      )
    : t('All statuses')
  const categoryLabel =
    categoriesQuery.data?.find((category) => category.id === categoryId)
      ?.name ?? t('All categories')

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(searchInput.trim())
      setPagination((current) => ({ ...current, pageIndex: 0 }))
    }, 300)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  const { table } = useDataTable({
    data: query.data?.items ?? [],
    columns,
    manualPagination: true,
    totalCount: query.data?.total ?? 0,
    pagination,
    onPaginationChange: setPagination,
  })

  if (query.isError) {
    return (
      <ErrorState
        title={t('Unable to load projects')}
        description={
          query.error instanceof Error ? query.error.message : undefined
        }
        onRetry={() => void query.refetch()}
      />
    )
  }

  return (
    <div className='space-y-3'>
      <div className='flex flex-wrap gap-2'>
        <div className='relative min-w-56 flex-1'>
          <Search
            aria-hidden='true'
            className='text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2'
          />
          <Input
            value={searchInput}
            onChange={(event) => setSearchInput(event.target.value)}
            placeholder={t('Search projects...')}
            aria-label={t('Search projects')}
            className='pl-8'
          />
        </div>
        <Select
          value={publication ?? 'all'}
          onValueChange={(value) => {
            setPublication(
              value === 'all' ? undefined : (value as ProjectPublicationStatus)
            )
            setPagination((current) => ({ ...current, pageIndex: 0 }))
          }}
        >
          <SelectTrigger
            aria-label={t('Filter by visibility')}
            className='w-36'
          >
            <SelectValue>{publicationLabel}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>{t('All visibility')}</SelectItem>
            {PROJECT_PUBLICATION_STATUS_OPTIONS.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {t(option.labelKey)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          value={development ?? 'all'}
          onValueChange={(value) => {
            setDevelopment(
              value === 'all' ? undefined : (value as ProjectDevelopmentStatus)
            )
            setPagination((current) => ({ ...current, pageIndex: 0 }))
          }}
        >
          <SelectTrigger
            aria-label={t('Filter by development status')}
            className='w-40'
          >
            <SelectValue>{developmentLabel}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>{t('All statuses')}</SelectItem>
            {PROJECT_DEVELOPMENT_STATUS_OPTIONS.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {t(option.labelKey)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          value={categoryId ? String(categoryId) : 'all'}
          onValueChange={(value) => {
            setCategoryId(value === 'all' ? undefined : Number(value))
            setPagination((current) => ({ ...current, pageIndex: 0 }))
          }}
        >
          <SelectTrigger aria-label={t('Filter by category')} className='w-40'>
            <SelectValue>{categoryLabel}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>{t('All categories')}</SelectItem>
            {(categoriesQuery.data ?? []).map((category) => (
              <SelectItem key={category.id} value={String(category.id)}>
                {category.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <DataTablePage
        table={table}
        columns={columns}
        isLoading={query.isLoading}
        emptyTitle={t('No matching projects')}
        emptyDescription={t('Adjust the filters to see more projects.')}
        skeletonKeyPrefix='admin-projects-skeleton'
      />
    </div>
  )
}
