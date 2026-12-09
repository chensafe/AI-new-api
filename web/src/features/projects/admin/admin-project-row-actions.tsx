import { useNavigate } from '@tanstack/react-router'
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
import { Eye, Pencil, Send, Trash2, Undo2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { DataTableRowActionMenu } from '@/components/data-table'
import {
  DropdownMenuItem,
  DropdownMenuShortcut,
} from '@/components/ui/dropdown-menu'

import {
  useDeleteProjectMutation,
  useUpdateProjectMutation,
} from '../hooks/use-project-mutations'
import type { ProjectAdminList } from '../types'

export function AdminProjectRowActions(props: { project: ProjectAdminList }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [deleteOpen, setDeleteOpen] = useState(false)
  const updateMutation = useUpdateProjectMutation()
  const deleteMutation = useDeleteProjectMutation()
  const published = props.project.publication_status === 'published'

  const togglePublished = () => {
    updateMutation.mutate(
      {
        projectId: props.project.id,
        request: {
          publication_status: published ? 'unlisted' : 'published',
        },
      },
      {
        onSuccess: () =>
          toast.success(
            published ? t('Project unlisted') : t('Project published')
          ),
      }
    )
  }

  return (
    <>
      <DataTableRowActionMenu ariaLabel={t('Open project actions')}>
        <DropdownMenuItem
          onClick={() =>
            navigate({
              to: '/projects/$projectId',
              params: { projectId: String(props.project.id) },
            })
          }
        >
          {t('View project')}
          <DropdownMenuShortcut>
            <Eye size={16} />
          </DropdownMenuShortcut>
        </DropdownMenuItem>
        <DropdownMenuItem
          onClick={() =>
            navigate({
              to: '/projects/$projectId/edit',
              params: { projectId: String(props.project.id) },
            })
          }
        >
          {t('Edit project')}
          <DropdownMenuShortcut>
            <Pencil size={16} />
          </DropdownMenuShortcut>
        </DropdownMenuItem>
        <DropdownMenuItem onClick={togglePublished}>
          {published ? t('Unlist project') : t('Publish project')}
          <DropdownMenuShortcut>
            {published ? <Undo2 size={16} /> : <Send size={16} />}
          </DropdownMenuShortcut>
        </DropdownMenuItem>
        <DropdownMenuItem
          className='text-destructive focus:text-destructive'
          onClick={() => setDeleteOpen(true)}
        >
          {t('Delete project')}
          <DropdownMenuShortcut>
            <Trash2 size={16} />
          </DropdownMenuShortcut>
        </DropdownMenuItem>
      </DataTableRowActionMenu>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={t('Delete project?')}
        desc={t(
          'This permanently removes the project, its team, screenshots, and likes.'
        )}
        confirmText={t('Delete project')}
        destructive
        isLoading={deleteMutation.isPending}
        handleConfirm={() =>
          deleteMutation.mutate(props.project.id, {
            onSuccess: () => {
              setDeleteOpen(false)
              toast.success(t('Project deleted'))
            },
          })
        }
      />
    </>
  )
}
