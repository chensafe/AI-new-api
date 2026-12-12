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
*/ import { Eye, Pencil } from 'lucide-react'
import { useState } from 'react'
import type { UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Markdown } from '@/components/ui/markdown'
import { Textarea } from '@/components/ui/textarea'

import type { ProjectFormValues } from '../lib/project-schema'

type ProjectMarkdownFieldProps = {
  form: UseFormReturn<ProjectFormValues>
  name: 'description' | 'contribution_guide'
  label: string
  placeholder?: string
}

export function ProjectMarkdownField(props: ProjectMarkdownFieldProps) {
  const { t } = useTranslation()
  const [preview, setPreview] = useState(false)
  const value = props.form.watch(props.name) as string

  return (
    <FormField
      control={props.form.control}
      name={props.name}
      render={({ field }) => (
        <FormItem>
          <div className='flex items-center justify-between gap-3'>
            <FormLabel>{props.label}</FormLabel>
            <div className='flex rounded-lg border p-0.5'>
              <Button
                type='button'
                variant={preview ? 'ghost' : 'secondary'}
                size='sm'
                onClick={() => setPreview(false)}
                aria-pressed={!preview}
              >
                <Pencil aria-hidden='true' />
                {t('Write')}
              </Button>
              <Button
                type='button'
                variant={preview ? 'secondary' : 'ghost'}
                size='sm'
                onClick={() => setPreview(true)}
                aria-pressed={preview}
              >
                <Eye aria-hidden='true' />
                {t('Preview')}
              </Button>
            </div>
          </div>
          {preview ? (
            <div className='bg-muted/30 min-h-40 rounded-lg border p-4'>
              {value ? (
                <Markdown>{value}</Markdown>
              ) : (
                <p className='text-muted-foreground text-sm'>
                  {t('Nothing to preview yet.')}
                </p>
              )}
            </div>
          ) : (
            <FormControl>
              <Textarea
                {...field}
                value={field.value ?? ''}
                placeholder={props.placeholder}
                className='min-h-40 font-mono text-sm'
              />
            </FormControl>
          )}
          <FormMessage />
        </FormItem>
      )}
    />
  )
}
