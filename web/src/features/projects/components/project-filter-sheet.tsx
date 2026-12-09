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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'

import { PROJECT_DEVELOPMENT_STATUS_OPTIONS } from '../constants'
import type { ProjectDevelopmentStatus } from '../types'

type ProjectFilterValues = {
  development?: ProjectDevelopmentStatus
  technology?: string
  tag?: string
}

type ProjectFilterSheetProps = ProjectFilterValues & {
  open: boolean
  onOpenChange: (open: boolean) => void
  onApply: (values: ProjectFilterValues) => void
}

export function ProjectFilterSheet(props: ProjectFilterSheetProps) {
  const { t } = useTranslation()
  const [draft, setDraft] = useState<ProjectFilterValues>({})

  useEffect(() => {
    if (!props.open) return
    setDraft({
      development: props.development,
      technology: props.technology,
      tag: props.tag,
    })
  }, [props.development, props.open, props.technology, props.tag])

  const apply = (values: ProjectFilterValues) => {
    props.onApply({
      development: values.development,
      technology: values.technology?.trim() || undefined,
      tag: values.tag?.trim() || undefined,
    })
    props.onOpenChange(false)
  }

  return (
    <Sheet open={props.open} onOpenChange={props.onOpenChange}>
      <SheetContent className='sm:max-w-md'>
        <SheetHeader>
          <SheetTitle>{t('Filter projects')}</SheetTitle>
          <SheetDescription>
            {t('Narrow the project list by development status and topics.')}
          </SheetDescription>
        </SheetHeader>

        <div className='flex-1 space-y-5 overflow-y-auto px-4'>
          <div className='space-y-2'>
            <Label htmlFor='project-filter-development'>
              {t('Development status')}
            </Label>
            <Select
              value={draft.development ?? 'all'}
              onValueChange={(value) =>
                setDraft((current) => ({
                  ...current,
                  development:
                    value === 'all'
                      ? undefined
                      : (value as ProjectDevelopmentStatus),
                }))
              }
            >
              <SelectTrigger id='project-filter-development' className='w-full'>
                <SelectValue>
                  {draft.development
                    ? t(
                        PROJECT_DEVELOPMENT_STATUS_OPTIONS.find(
                          (option) => option.value === draft.development
                        )?.labelKey ?? ''
                      )
                    : t('All statuses')}
                </SelectValue>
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
          </div>

          <div className='space-y-2'>
            <Label htmlFor='project-filter-technology'>{t('Technology')}</Label>
            <Input
              id='project-filter-technology'
              value={draft.technology ?? ''}
              onChange={(event) =>
                setDraft((current) => ({
                  ...current,
                  technology: event.target.value,
                }))
              }
              placeholder={t('Go, React, Python...')}
            />
          </div>

          <div className='space-y-2'>
            <Label htmlFor='project-filter-tag'>{t('Tag')}</Label>
            <Input
              id='project-filter-tag'
              value={draft.tag ?? ''}
              onChange={(event) =>
                setDraft((current) => ({
                  ...current,
                  tag: event.target.value,
                }))
              }
              placeholder={t('AI, developer tools, education...')}
            />
          </div>
        </div>

        <SheetFooter className='flex-row justify-between border-t'>
          <Button type='button' variant='ghost' onClick={() => apply({})}>
            {t('Reset filters')}
          </Button>
          <Button type='button' onClick={() => apply(draft)}>
            {t('Apply filters')}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  )
}
