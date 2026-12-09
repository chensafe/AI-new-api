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
import { SlidersHorizontal } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

import { PROJECT_SORT_OPTIONS } from '../constants'
import type { ProjectSort } from '../types'

type ProjectToolbarProps = {
  resultCount: number
  sort: ProjectSort
  onSortChange: (sort: ProjectSort) => void
  onOpenFilters: () => void
  activeFilterCount: number
}

export function ProjectToolbar(props: ProjectToolbarProps) {
  const { t } = useTranslation()
  const selectedSort = PROJECT_SORT_OPTIONS.find(
    (option) => option.value === props.sort
  )

  return (
    <div className='flex flex-wrap items-center justify-between gap-3'>
      <p className='text-muted-foreground text-sm'>
        {t('{{count}} projects', { count: props.resultCount })}
      </p>
      <div className='flex items-center gap-2'>
        <Select
          value={props.sort}
          onValueChange={(value) => props.onSortChange(value as ProjectSort)}
        >
          <SelectTrigger aria-label={t('Sort projects')} className='h-8 w-36'>
            <SelectValue>
              {selectedSort ? t(selectedSort.labelKey) : ''}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {PROJECT_SORT_OPTIONS.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {t(option.labelKey)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={props.onOpenFilters}
          className='h-8 gap-1.5'
        >
          <SlidersHorizontal aria-hidden='true' />
          {t('Filters')}
          {props.activeFilterCount > 0 && (
            <Badge variant='secondary' className='h-5 min-w-5 px-1.5'>
              {props.activeFilterCount}
            </Badge>
          )}
        </Button>
      </div>
    </div>
  )
}
