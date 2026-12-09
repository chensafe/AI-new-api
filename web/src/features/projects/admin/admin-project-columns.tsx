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
import type { ColumnDef } from '@tanstack/react-table'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { StatusBadge } from '@/components/status-badge'
import { toIntlLocale } from '@/i18n/languages'
import { formatCompactNumber, formatTimestampRelative } from '@/lib/format'

import { ProjectStatusBadge } from '../components/project-status-badge'
import {
  PROJECT_DEVELOPMENT_STATUS_LABEL_KEYS,
  PROJECT_PUBLICATION_STATUS_LABEL_KEYS,
} from '../constants'
import type { ProjectAdminList, ProjectPublicationStatus } from '../types'
import { AdminProjectRowActions } from './admin-project-row-actions'

const publicationVariant: Record<
  ProjectPublicationStatus,
  'success' | 'neutral' | 'warning'
> = {
  draft: 'neutral',
  published: 'success',
  unlisted: 'warning',
}

export function useAdminProjectColumns(): ColumnDef<ProjectAdminList>[] {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)

  return useMemo(
    (): ColumnDef<ProjectAdminList>[] => [
      {
        accessorKey: 'title',
        id: 'title',
        header: t('Project'),
        meta: { mobileTitle: true },
        cell: ({ row }) => (
          <div className='min-w-0'>
            <p className='truncate font-medium'>{row.original.title}</p>
            <p className='text-muted-foreground truncate text-xs'>
              {row.original.owner?.display_name || '-'}
            </p>
          </div>
        ),
        size: 240,
      },
      {
        id: 'category',
        header: t('Category'),
        meta: { mobileHidden: true },
        cell: ({ row }) => row.original.category?.name || '-',
        size: 120,
      },
      {
        accessorKey: 'publication_status',
        id: 'publication_status',
        header: t('Visibility'),
        meta: { mobileBadge: true },
        cell: ({ row }) => (
          <StatusBadge
            label={t(
              PROJECT_PUBLICATION_STATUS_LABEL_KEYS[
                row.original.publication_status
              ]
            )}
            variant={publicationVariant[row.original.publication_status]}
            copyable={false}
          />
        ),
        size: 110,
      },
      {
        accessorKey: 'development_status',
        id: 'development_status',
        header: t('Development status'),
        meta: { mobileBadge: true },
        cell: ({ row }) => (
          <div
            title={t(
              PROJECT_DEVELOPMENT_STATUS_LABEL_KEYS[
                row.original.development_status
              ]
            )}
          >
            <ProjectStatusBadge status={row.original.development_status} />
          </div>
        ),
        size: 130,
      },
      {
        accessorKey: 'like_count',
        id: 'likes',
        header: t('Likes'),
        meta: { mobileHidden: true },
        cell: ({ row }) => formatCompactNumber(row.original.like_count, locale),
        size: 80,
      },
      {
        accessorKey: 'view_count',
        id: 'views',
        header: t('Views'),
        meta: { mobileHidden: true },
        cell: ({ row }) => formatCompactNumber(row.original.view_count, locale),
        size: 80,
      },
      {
        accessorKey: 'updated_at',
        id: 'updated_at',
        header: t('Updated'),
        meta: { mobileHidden: true },
        cell: ({ row }) =>
          formatTimestampRelative(row.original.updated_at, 'seconds', locale),
        size: 130,
      },
      {
        id: 'actions',
        header: () => t('Actions'),
        cell: ({ row }) => <AdminProjectRowActions project={row.original} />,
        meta: { pinned: 'right' as const },
      },
    ],
    [locale, t]
  )
}
