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
import { Search, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

type ProjectSearchProps = {
  value: string
  onChange: (value: string) => void
  onClear: () => void
  className?: string
}

export function ProjectSearch(props: ProjectSearchProps) {
  const { t } = useTranslation()

  return (
    <div className={cn('relative w-full', props.className)}>
      <Search
        aria-hidden='true'
        className='text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2'
      />
      <Input
        type='search'
        value={props.value}
        onChange={(event) => props.onChange(event.target.value)}
        placeholder={t('Search projects, technologies, or tags...')}
        aria-label={t('Search projects')}
        className='h-10 pr-10 pl-9'
      />
      {props.value && (
        <Button
          type='button'
          variant='ghost'
          size='icon-sm'
          onClick={props.onClear}
          aria-label={t('Clear search')}
          className='absolute top-1/2 right-1.5 -translate-y-1/2'
        >
          <X aria-hidden='true' />
        </Button>
      )}
    </div>
  )
}
