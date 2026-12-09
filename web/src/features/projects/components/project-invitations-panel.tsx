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
import { Link } from '@tanstack/react-router'
import { Check, UserPlus, X } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Separator } from '@/components/ui/separator'
import { toIntlLocale } from '@/i18n/languages'
import { formatTimestampRelative } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

import { useProjectInvitationMutations } from '../hooks/use-project-invitations'
import type { ProjectInvitation } from '../types'

type ProjectInvitationsPanelProps = {
  invitations: ProjectInvitation[]
  loading: boolean
}

export function ProjectInvitationsPanel(props: ProjectInvitationsPanelProps) {
  const { t, i18n } = useTranslation()
  const { accept, decline } = useProjectInvitationMutations()
  const [selectedInvitation, setSelectedInvitation] =
    useState<ProjectInvitation | null>(null)
  const [acceptDialogOpen, setAcceptDialogOpen] = useState(false)
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)

  const confirmAccept = () => {
    if (!selectedInvitation) return
    accept.mutate(selectedInvitation.id, {
      onSuccess: () => {
        setAcceptDialogOpen(false)
        toast.success(t('Project invitation accepted'))
      },
      onError: (error) => {
        handleServerError(error, t('Unable to accept project invitation'))
      },
    })
  }

  const declineInvitation = (invitation: ProjectInvitation) => {
    decline.mutate(invitation.id, {
      onSuccess: () => toast.success(t('Project invitation declined')),
      onError: (error) => {
        handleServerError(error, t('Unable to decline project invitation'))
      },
    })
  }

  if (props.loading) {
    return (
      <Empty className='min-h-48 border-0 p-4'>
        <EmptyHeader>
          <EmptyMedia variant='icon'>
            <UserPlus />
          </EmptyMedia>
          <EmptyTitle>{t('Loading...')}</EmptyTitle>
          <EmptyDescription>{t('Project invitations')}</EmptyDescription>
        </EmptyHeader>
      </Empty>
    )
  }

  if (props.invitations.length === 0) {
    return (
      <Empty className='min-h-48 border-0 p-4'>
        <EmptyHeader>
          <EmptyMedia variant='icon'>
            <UserPlus />
          </EmptyMedia>
          <EmptyTitle>{t('No pending project invitations')}</EmptyTitle>
        </EmptyHeader>
      </Empty>
    )
  }

  return (
    <>
      <ScrollArea className='h-[min(52vh,28rem)] pr-3'>
        <div className='flex flex-col'>
          {props.invitations.map((invitation, index) => (
            <div key={invitation.id}>
              <div className='space-y-3 py-3'>
                <div className='min-w-0'>
                  <div className='flex flex-wrap items-center gap-2'>
                    <Link
                      to='/projects/$projectId/'
                      params={{ projectId: String(invitation.project_id) }}
                      className='truncate text-sm font-medium hover:underline'
                    >
                      {invitation.project_title}
                    </Link>
                    <Badge variant='secondary'>{t('Invitation')}</Badge>
                  </div>
                  <p className='text-muted-foreground mt-1 line-clamp-2 text-xs'>
                    {invitation.project_summary}
                  </p>
                  <p className='text-muted-foreground mt-2 text-xs'>
                    {t('Invited by {{name}} as {{role}}', {
                      name: invitation.owner_name,
                      role: invitation.role,
                    })}
                  </p>
                  <p className='text-muted-foreground mt-1 text-xs'>
                    {formatTimestampRelative(
                      invitation.created_at,
                      'seconds',
                      locale
                    )}
                  </p>
                </div>
                <div className='flex gap-2'>
                  <Button
                    size='sm'
                    onClick={() => {
                      setSelectedInvitation(invitation)
                      setAcceptDialogOpen(true)
                    }}
                    disabled={accept.isPending || decline.isPending}
                  >
                    <Check aria-hidden='true' />
                    {t('Accept')}
                  </Button>
                  <Button
                    size='sm'
                    variant='outline'
                    onClick={() => declineInvitation(invitation)}
                    disabled={accept.isPending || decline.isPending}
                  >
                    <X aria-hidden='true' />
                    {t('Decline')}
                  </Button>
                </div>
              </div>
              {index < props.invitations.length - 1 ? <Separator /> : null}
            </div>
          ))}
        </div>
      </ScrollArea>

      <ConfirmDialog
        open={acceptDialogOpen}
        onOpenChange={(open) => {
          if (!open) setAcceptDialogOpen(false)
        }}
        title={t('Accept project invitation?')}
        desc={t('You will be added to {{project}} as {{role}}.', {
          project: selectedInvitation?.project_title ?? '',
          role: selectedInvitation?.role ?? '',
        })}
        confirmText={t('Accept invitation')}
        isLoading={accept.isPending}
        handleConfirm={confirmAccept}
      />
    </>
  )
}
