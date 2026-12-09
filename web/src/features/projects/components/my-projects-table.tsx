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
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTablePage, useDataTable } from '@/components/data-table'
import { ErrorState } from '@/components/error-state'

import { PROJECTS_DEFAULT_PAGE_SIZE } from '../constants'
import { useMyProjectsQuery } from '../hooks/use-project-query'
import { useMyProjectsColumns } from './my-projects-columns'

export function MyProjectsTable() {
  const { t } = useTranslation()
  const columns = useMyProjectsColumns()
  const [pagination, setPagination] = useState<PaginationState>({
    pageIndex: 0,
    pageSize: PROJECTS_DEFAULT_PAGE_SIZE,
  })
  const query = useMyProjectsQuery({
    p: pagination.pageIndex + 1,
    page_size: pagination.pageSize,
  })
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
        title={t('Unable to load your projects')}
        description={
          query.error instanceof Error ? query.error.message : undefined
        }
        onRetry={() => void query.refetch()}
      />
    )
  }

  return (
    <DataTablePage
      table={table}
      columns={columns}
      isLoading={query.isLoading}
      emptyTitle={t('No projects yet')}
      emptyDescription={t(
        'Publish your first project to start building your portfolio.'
      )}
      skeletonKeyPrefix='my-projects-skeleton'
    />
  )
}
