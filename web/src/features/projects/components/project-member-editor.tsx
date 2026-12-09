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
import { Plus, Trash2, UserPlus } from 'lucide-react'
import { useFieldArray, type UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import type { AuthUser } from '@/stores/auth-store'

import { PROJECTS_MAX_MEMBERS } from '../constants'
import type { ProjectFormValues } from '../lib/project-schema'

type ProjectMemberEditorProps = {
  form: UseFormReturn<ProjectFormValues>
  currentUser?: AuthUser | null
}

export function ProjectMemberEditor(props: ProjectMemberEditorProps) {
  const { t } = useTranslation()
  const { fields, append, remove } = useFieldArray({
    control: props.form.control,
    name: 'members',
  })
  const hasSelf = fields.some(
    (member) => member.user_id === props.currentUser?.id
  )

  const addSelf = () => {
    if (!props.currentUser || hasSelf) return
    append({
      user_id: props.currentUser.id,
      status: 'accepted',
      name:
        props.currentUser.display_name ||
        props.currentUser.username ||
        t('Project owner'),
      student_id: props.currentUser.student_id || props.currentUser.username,
      role: t('Maintainer'),
    })
  }

  const addExternal = () => {
    append({ name: '', student_id: '', role: '', status: 'accepted' })
  }
  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <div>
          <p className='text-sm font-medium'>{t('Team members')}</p>
          <p className='text-muted-foreground text-xs'>
            {t(
              'Enter the exact student ID to invite a site user. Invitations must be accepted before the member appears publicly.'
            )}
          </p>
        </div>
        <div className='flex gap-2'>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={addSelf}
            disabled={
              !props.currentUser ||
              hasSelf ||
              fields.length >= PROJECTS_MAX_MEMBERS
            }
          >
            <UserPlus aria-hidden='true' />
            {t('Add me')}
          </Button>
          <Button
            type='button'
            variant='outline'
            size='sm'
            onClick={addExternal}
            disabled={fields.length >= PROJECTS_MAX_MEMBERS}
          >
            <Plus aria-hidden='true' />
            {t('Add member')}
          </Button>
        </div>
      </div>

      {fields.length === 0 ? (
        <div className='text-muted-foreground rounded-xl border border-dashed px-4 py-6 text-center text-sm'>
          {t('No team members added yet.')}
        </div>
      ) : (
        <div className='space-y-3'>
          {fields.map((member, index) => {
            const linked = Boolean(member.user_id)
            const pending = member.status === 'pending'
            return (
              <div key={member.id} className='rounded-xl border p-4'>
                <div className='mb-3 flex items-center justify-between gap-2'>
                  <div className='flex items-center gap-2'>
                    <span className='text-sm font-medium'>
                      {t('Member {{index}}', { index: index + 1 })}
                    </span>
                    {linked && (
                      <Badge variant={pending ? 'warning' : 'secondary'}>
                        {pending
                          ? t('Awaiting confirmation')
                          : t('Site member')}
                      </Badge>
                    )}
                  </div>
                  <Button
                    type='button'
                    variant='ghost'
                    size='icon-sm'
                    onClick={() => remove(index)}
                    aria-label={t('Remove member {{index}}', {
                      index: index + 1,
                    })}
                  >
                    <Trash2 aria-hidden='true' />
                  </Button>
                </div>

                <div className='grid gap-3 sm:grid-cols-2'>
                  <FormField
                    control={props.form.control}
                    name={`members.${index}.name`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Name')}</FormLabel>
                        <FormControl>
                          <Input {...field} disabled={linked} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={props.form.control}
                    name={`members.${index}.student_id`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Student ID')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            value={field.value ?? ''}
                            disabled={linked}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={props.form.control}
                    name={`members.${index}.role`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Role')}</FormLabel>
                        <FormControl>
                          <Input {...field} placeholder={t('Maintainer')} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={props.form.control}
                    name={`members.${index}.profile_url`}
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Profile URL')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            value={field.value ?? ''}
                            placeholder='https://'
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={props.form.control}
                    name={`members.${index}.avatar_url`}
                    render={({ field }) => (
                      <FormItem className='sm:col-span-2'>
                        <FormLabel>{t('Avatar URL')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            value={field.value ?? ''}
                            placeholder='https://'
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}
