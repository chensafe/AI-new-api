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
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'

import {
  useCreateProjectCategoryMutation,
  useUpdateProjectCategoryMutation,
} from '../hooks/use-project-mutations'
import type { ProjectAdminCategory } from '../types'

type CategoryDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  category?: ProjectAdminCategory
}

export function CategoryDialog(props: CategoryDialogProps) {
  const { t } = useTranslation()
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [sortOrder, setSortOrder] = useState(0)
  const [enabled, setEnabled] = useState(true)
  const createMutation = useCreateProjectCategoryMutation()
  const updateMutation = useUpdateProjectCategoryMutation()
  const saving = createMutation.isPending || updateMutation.isPending

  useEffect(() => {
    if (!props.open) return
    setName(props.category?.name ?? '')
    setDescription(props.category?.description ?? '')
    setSortOrder(props.category?.sort_order ?? 0)
    setEnabled(props.category?.enabled ?? true)
  }, [props.category, props.open])

  const save = () => {
    const trimmed = name.trim()
    if (!trimmed) return
    const request = {
      name: trimmed,
      description: description.trim(),
      sort_order: sortOrder,
      enabled,
    }
    if (props.category) {
      updateMutation.mutate(
        { categoryId: props.category.id, request },
        {
          onSuccess: () => {
            toast.success(t('Category updated'))
            props.onOpenChange(false)
          },
        }
      )
      return
    }
    createMutation.mutate(request, {
      onSuccess: () => {
        toast.success(t('Category created'))
        props.onOpenChange(false)
      },
    })
  }

  return (
    <Dialog open={props.open} onOpenChange={props.onOpenChange}>
      <DialogContent className='max-w-lg'>
        <DialogHeader>
          <DialogTitle>
            {props.category ? t('Edit category') : t('Create category')}
          </DialogTitle>
          <DialogDescription>
            {t('Categories organize projects across the project square.')}
          </DialogDescription>
        </DialogHeader>

        <div className='space-y-4'>
          <div className='space-y-2'>
            <Label htmlFor='project-category-name' required>
              {t('Name')}
            </Label>
            <Input
              id='project-category-name'
              value={name}
              onChange={(event) => setName(event.target.value)}
              aria-invalid={!name.trim()}
            />
          </div>
          <div className='space-y-2'>
            <Label htmlFor='project-category-description'>
              {t('Description')}
            </Label>
            <Textarea
              id='project-category-description'
              value={description}
              onChange={(event) => setDescription(event.target.value)}
              className='min-h-20'
            />
          </div>
          <div className='grid grid-cols-2 gap-4'>
            <div className='space-y-2'>
              <Label htmlFor='project-category-sort'>{t('Sort order')}</Label>
              <Input
                id='project-category-sort'
                type='number'
                value={sortOrder}
                onChange={(event) => setSortOrder(Number(event.target.value))}
              />
            </div>
            <div className='flex items-center justify-between rounded-lg border px-3 py-2'>
              <Label htmlFor='project-category-enabled'>{t('Enabled')}</Label>
              <Switch
                id='project-category-enabled'
                checked={enabled}
                onCheckedChange={setEnabled}
              />
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button
            type='button'
            variant='outline'
            onClick={() => props.onOpenChange(false)}
            disabled={saving}
          >
            {t('Cancel')}
          </Button>
          <Button
            type='button'
            onClick={save}
            disabled={saving || !name.trim()}
          >
            {saving ? t('Saving...') : t('Save')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
