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
import { ExternalLink, LogIn, Mail, Users } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

import { splitProjectList } from '../lib/project-schema'
import type { ProjectMember } from '../types'

type ProjectCollaborationProps = {
  members?: ProjectMember[]
  recruitingRoles?: string
  contactUrl?: string
  canViewContact: boolean
  onLogin: () => void
}

export function ProjectCollaboration(props: ProjectCollaborationProps) {
  const { t } = useTranslation()
  const roles = splitProjectList(props.recruitingRoles)
  let contactContent: ReactNode
  if (!props.canViewContact) {
    contactContent = (
      <div className='space-y-3'>
        <p className='text-muted-foreground text-sm'>
          {t('Sign in to view the project contact details.')}
        </p>
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={props.onLogin}
        >
          <LogIn aria-hidden='true' />
          {t('Sign in to view contact')}
        </Button>
      </div>
    )
  } else if (props.contactUrl) {
    contactContent = (
      <Button
        variant='outline'
        size='sm'
        render={
          <a
            href={props.contactUrl}
            target='_blank'
            rel='noopener noreferrer'
          />
        }
      >
        {t('Contact the team')}
        <ExternalLink aria-hidden='true' className='size-3.5!' />
      </Button>
    )
  } else {
    contactContent = (
      <p className='text-muted-foreground text-sm'>
        {t('No contact details were provided.')}
      </p>
    )
  }

  return (
    <div className='space-y-4'>
      {Boolean(props.members?.length) && (
        <Card>
          <CardHeader>
            <CardTitle className='flex items-center gap-2'>
              <Users aria-hidden='true' className='size-4' />
              {t('Team')}
            </CardTitle>
          </CardHeader>
          <CardContent className='space-y-3'>
            {props.members?.map((member) => {
              const memberName = (
                <>
                  <p className='text-sm font-medium'>{member.name}</p>
                  <p className='text-muted-foreground text-xs'>{member.role}</p>
                </>
              )
              return (
                <div key={member.id} className='flex items-center gap-3'>
                  <Avatar size='sm'>
                    {member.avatar_url && (
                      <AvatarImage src={member.avatar_url} alt={member.name} />
                    )}
                    <AvatarFallback>
                      {member.name.slice(0, 1).toUpperCase()}
                    </AvatarFallback>
                  </Avatar>
                  {member.profile_url ? (
                    <a
                      href={member.profile_url}
                      target='_blank'
                      rel='noopener noreferrer'
                      className='hover:text-primary focus-visible:ring-ring/50 rounded-sm focus-visible:ring-3 focus-visible:outline-none'
                    >
                      {memberName}
                    </a>
                  ) : (
                    <div>{memberName}</div>
                  )}
                </div>
              )
            })}
          </CardContent>
        </Card>
      )}

      {roles.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>{t('Open roles')}</CardTitle>
          </CardHeader>
          <CardContent className='flex flex-wrap gap-2'>
            {roles.map((role) => (
              <Badge key={role} variant='warning'>
                {role}
              </Badge>
            ))}
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className='flex items-center gap-2'>
            <Mail aria-hidden='true' className='size-4' />
            {t('Contact')}
          </CardTitle>
        </CardHeader>
        <CardContent>{contactContent}</CardContent>
      </Card>
    </div>
  )
}
