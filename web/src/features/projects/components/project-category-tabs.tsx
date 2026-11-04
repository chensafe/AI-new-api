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
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

import type { ProjectCategory } from '../types'

type ProjectCategoryTabsProps = {
  categories: ProjectCategory[]
  value?: number
  onChange: (category?: number) => void
}

export function ProjectCategoryTabs(props: ProjectCategoryTabsProps) {
  const { t } = useTranslation()
  const items = [
    { id: undefined, name: t('All projects') },
    ...props.categories.map((category) => ({
      id: category.id,
      name: category.name,
    })),
  ]

  return (
    <div
      role='tablist'
      aria-label={t('Project categories')}
      className='hover-scrollbar flex gap-1 overflow-x-auto pb-1'
    >
      {items.map((item) => {
        const active = props.value === item.id
        return (
          <Button
            key={item.id ?? 'all'}
            type='button'
            variant='ghost'
            role='tab'
            aria-selected={active}
            onClick={() => props.onChange(item.id)}
            className={cn(
              'relative h-9 shrink-0 rounded-none px-3 text-sm',
              active
                ? 'text-foreground after:bg-primary after:absolute after:inset-x-2 after:bottom-0 after:h-0.5'
                : 'text-muted-foreground hover:text-foreground'
            )}
          >
            {item.name}
          </Button>
        )
      })}
    </div>
  )
}
