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
*/ import type { ColumnDef } from '@tanstack/react-table'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { StatusBadge } from '@/components/status-badge'
import { toIntlLocale } from '@/i18n/languages'
import { formatCompactNumber, formatTimestampRelative } from '@/lib/format'

import { PROJECT_PUBLICATION_STATUS_LABEL_KEYS } from '../constants'
import type { OwnedProject, ProjectPublicationStatus } from '../types'
import { MyProjectsRowActions } from './my-projects-row-actions'
import { ProjectStatusBadge } from './project-status-badge'

const publicationVariant: Record<
  ProjectPublicationStatus,
  'success' | 'neutral' | 'warning'
> = {
  draft: 'neutral',
  published: 'success',
  unlisted: 'warning',
}

export function useMyProjectsColumns(): ColumnDef<OwnedProject>[] {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)

  return useMemo(
    (): ColumnDef<OwnedProject>[] => [
      {
        accessorKey: 'title',
        id: 'title',
        header: t('Project'),
        meta: { mobileTitle: true },
        cell: ({ row }) => (
          <div className='min-w-0'>
            <p className='truncate font-medium'>{row.original.title}</p>
            <p className='text-muted-foreground truncate text-xs'>
              {row.original.summary}
            </p>
          </div>
        ),
        size: 260,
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
          <ProjectStatusBadge status={row.original.development_status} />
        ),
        size: 130,
      },
      {
        accessorKey: 'like_count',
        id: 'like_count',
        header: t('Likes'),
        meta: { mobileHidden: true },
        cell: ({ row }) => formatCompactNumber(row.original.like_count, locale),
        size: 80,
      },
      {
        accessorKey: 'view_count',
        id: 'view_count',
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
        cell: ({ row }) => <MyProjectsRowActions project={row.original} />,
        meta: { pinned: 'right' as const },
      },
    ],
    [locale, t]
  )
}
