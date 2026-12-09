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
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import {
  DataTablePage,
  DataTableRowActionMenu,
  useDataTable,
} from '@/components/data-table'
import { ErrorState } from '@/components/error-state'
import { Button } from '@/components/ui/button'
import {
  DropdownMenuItem,
  DropdownMenuShortcut,
} from '@/components/ui/dropdown-menu'
import { Switch } from '@/components/ui/switch'

import {
  useDeleteProjectCategoryMutation,
  useUpdateProjectCategoryMutation,
} from '../hooks/use-project-mutations'
import { useProjectAdminCategoriesQuery } from '../hooks/use-projects-query'
import type { ProjectAdminCategory } from '../types'
import { CategoryDialog } from './category-dialog'

export function AdminCategoriesTable() {
  const { t } = useTranslation()
  const query = useProjectAdminCategoriesQuery()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<ProjectAdminCategory>()
  const [deleting, setDeleting] = useState<ProjectAdminCategory>()
  const deleteMutation = useDeleteProjectCategoryMutation()
  const updateMutation = useUpdateProjectCategoryMutation()

  const columns = useMemo<ColumnDef<ProjectAdminCategory>[]>(
    () => [
      {
        accessorKey: 'name',
        id: 'name',
        header: t('Name'),
        meta: { mobileTitle: true },
        cell: ({ row }) => (
          <div>
            <p className='font-medium'>{row.original.name}</p>
            {row.original.description && (
              <p className='text-muted-foreground line-clamp-1 text-xs'>
                {row.original.description}
              </p>
            )}
          </div>
        ),
      },
      {
        accessorKey: 'sort_order',
        id: 'sort_order',
        header: t('Sort order'),
        meta: { mobileHidden: true },
      },
      {
        accessorKey: 'enabled',
        id: 'enabled',
        header: t('Enabled'),
        meta: { mobileBadge: true },
        cell: ({ row }) => (
          <Switch
            checked={row.original.enabled}
            aria-label={t('Toggle category {{name}}', {
              name: row.original.name,
            })}
            onCheckedChange={(enabled) =>
              updateMutation.mutate({
                categoryId: row.original.id,
                request: {
                  name: row.original.name,
                  description: row.original.description,
                  sort_order: row.original.sort_order,
                  enabled,
                },
              })
            }
          />
        ),
      },
      {
        id: 'actions',
        header: () => t('Actions'),
        cell: ({ row }) => (
          <DataTableRowActionMenu ariaLabel={t('Open category actions')}>
            <DropdownMenuItem
              onClick={() => {
                setEditing(row.original)
                setDialogOpen(true)
              }}
            >
              {t('Edit')}
              <DropdownMenuShortcut>
                <Pencil size={16} />
              </DropdownMenuShortcut>
            </DropdownMenuItem>
            <DropdownMenuItem
              className='text-destructive focus:text-destructive'
              onClick={() => setDeleting(row.original)}
            >
              {t('Delete')}
              <DropdownMenuShortcut>
                <Trash2 size={16} />
              </DropdownMenuShortcut>
            </DropdownMenuItem>
          </DataTableRowActionMenu>
        ),
        meta: { pinned: 'right' as const },
      },
    ],
    [t, updateMutation]
  )

  const { table } = useDataTable({
    data: query.data ?? [],
    columns,
  })

  if (query.isError) {
    return (
      <ErrorState
        title={t('Unable to load categories')}
        description={
          query.error instanceof Error ? query.error.message : undefined
        }
        onRetry={() => void query.refetch()}
      />
    )
  }

  return (
    <div className='space-y-3'>
      <div className='flex justify-end'>
        <Button
          type='button'
          onClick={() => {
            setEditing(undefined)
            setDialogOpen(true)
          }}
        >
          <Plus aria-hidden='true' />
          {t('Create category')}
        </Button>
      </div>
      <DataTablePage
        table={table}
        columns={columns}
        isLoading={query.isLoading}
        emptyTitle={t('No categories yet')}
        emptyDescription={t('Create a category to organize projects.')}
        skeletonKeyPrefix='admin-categories-skeleton'
      />

      <CategoryDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        category={editing}
      />
      <ConfirmDialog
        open={Boolean(deleting)}
        onOpenChange={(open) => !open && setDeleting(undefined)}
        title={t('Delete category?')}
        desc={t(
          'Categories can only be deleted when no projects reference them.'
        )}
        confirmText={t('Delete')}
        destructive
        isLoading={deleteMutation.isPending}
        handleConfirm={() => {
          if (!deleting) return
          deleteMutation.mutate(deleting.id, {
            onSuccess: () => {
              toast.success(t('Category deleted'))
              setDeleting(undefined)
            },
          })
        }}
      />
    </div>
  )
}
