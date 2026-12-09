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
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

type ProjectPaginationProps = {
  page: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
}

function visiblePages(page: number, pageCount: number): Array<number | string> {
  if (pageCount <= 7) {
    return Array.from({ length: pageCount }, (_, index) => index + 1)
  }
  const pages = new Set([1, pageCount, page - 1, page, page + 1])
  if (page <= 3) {
    pages.add(2)
    pages.add(3)
    pages.add(4)
  }
  if (page >= pageCount - 2) {
    pages.add(pageCount - 1)
    pages.add(pageCount - 2)
    pages.add(pageCount - 3)
  }
  const sorted = [...pages]
    .filter((value) => value >= 1 && value <= pageCount)
    .sort((a, b) => a - b)
  const result: Array<number | string> = []
  for (let index = 0; index < sorted.length; index++) {
    const current = sorted[index]
    const previous = sorted[index - 1]
    if (previous && current - previous > 1) result.push(`gap-${previous}`)
    result.push(current)
  }
  return result
}

export function ProjectPagination(props: ProjectPaginationProps) {
  const { t } = useTranslation()
  const pageCount = Math.max(1, Math.ceil(props.total / props.pageSize))
  if (pageCount <= 1) return null

  return (
    <nav
      aria-label={t('Project pagination')}
      className='flex flex-wrap items-center justify-center gap-1 pt-6'
    >
      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={props.page <= 1}
        onClick={() => props.onPageChange(props.page - 1)}
      >
        <ChevronLeft aria-hidden='true' />
        {t('Previous')}
      </Button>
      {visiblePages(props.page, pageCount).map((value) =>
        typeof value === 'number' ? (
          <Button
            key={value}
            type='button'
            variant={value === props.page ? 'outline' : 'ghost'}
            size='icon-sm'
            aria-current={value === props.page ? 'page' : undefined}
            aria-label={t('Page {{page}}', { page: value })}
            onClick={() => props.onPageChange(value)}
          >
            {value}
          </Button>
        ) : (
          <span key={value} aria-hidden='true' className='px-1'>
            …
          </span>
        )
      )}
      <Button
        type='button'
        variant='outline'
        size='sm'
        disabled={props.page >= pageCount}
        onClick={() => props.onPageChange(props.page + 1)}
      >
        {t('Next')}
        <ChevronRight aria-hidden='true' />
      </Button>
    </nav>
  )
}
