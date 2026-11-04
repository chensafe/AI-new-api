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
import { Eye, FolderGit2, Heart, Send, Users } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { toIntlLocale } from '@/i18n/languages'
import { formatCompactNumber } from '@/lib/format'

import { useProjectAdminOverviewQuery } from '../hooks/use-projects-query'

export function AdminOverview() {
  const { t, i18n } = useTranslation()
  const query = useProjectAdminOverviewQuery()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const overview = query.data

  const cards = [
    {
      key: 'total',
      label: t('All projects'),
      value: overview?.total,
      icon: FolderGit2,
    },
    {
      key: 'published',
      label: t('Published'),
      value: overview?.published,
      icon: Send,
    },
    {
      key: 'draft',
      label: t('Draft'),
      value: overview?.draft,
      icon: FolderGit2,
    },
    {
      key: 'unlisted',
      label: t('Unlisted'),
      value: overview?.unlisted,
      icon: FolderGit2,
    },
    {
      key: 'recruiting',
      label: t('Recruiting'),
      value: overview?.recruiting,
      icon: Users,
    },
    {
      key: 'likes',
      label: t('Likes'),
      value: overview?.likes,
      icon: Heart,
    },
    {
      key: 'views',
      label: t('Views'),
      value: overview?.views,
      icon: Eye,
    },
  ]

  return (
    <div className='grid gap-3 sm:grid-cols-2 xl:grid-cols-4'>
      {cards.map((card) => {
        const Icon = card.icon
        return (
          <Card key={card.key}>
            <CardHeader className='flex flex-row items-center justify-between gap-3'>
              <CardTitle className='text-muted-foreground text-sm font-medium'>
                {card.label}
              </CardTitle>
              <Icon
                aria-hidden='true'
                className='text-muted-foreground size-4'
              />
            </CardHeader>
            <CardContent>
              {query.isLoading ? (
                <Skeleton className='h-8 w-20' />
              ) : (
                <p className='text-2xl font-semibold'>
                  {formatCompactNumber(card.value, locale)}
                </p>
              )}
            </CardContent>
          </Card>
        )
      })}
    </div>
  )
}
