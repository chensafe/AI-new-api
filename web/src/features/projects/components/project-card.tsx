import { Link } from '@tanstack/react-router'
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
import { Eye, Heart, Users } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { toIntlLocale } from '@/i18n/languages'
import { formatCompactNumber, formatTimestampRelative } from '@/lib/format'

import { splitProjectList } from '../lib/project-schema'
import type { ProjectList } from '../types'
import { ProjectMemberAvatars } from './project-member-avatars'
import { ProjectStatusBadge } from './project-status-badge'

export function ProjectCard(props: { project: ProjectList }) {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const techStack = splitProjectList(props.project.tech_stack).slice(0, 4)
  const tags = splitProjectList(props.project.tags).slice(0, 2)

  return (
    <Card className='group ring-foreground/10 hover:ring-primary/35 relative h-full gap-0 py-0 transition-colors'>
      <Link
        to='/projects/$projectId'
        params={{ projectId: String(props.project.id) }}
        aria-label={t('View project {{title}}', {
          title: props.project.title,
        })}
        className='focus-visible:ring-ring/50 absolute inset-0 z-10 rounded-xl focus-visible:ring-3 focus-visible:outline-none'
      />
      <div className='bg-muted relative aspect-[2/1] overflow-hidden'>
        {props.project.cover_image_url ? (
          <img
            src={props.project.cover_image_url}
            alt=''
            loading='lazy'
            className='size-full object-cover transition-transform duration-200 group-hover:scale-[1.015]'
          />
        ) : (
          <div className='border-border/60 flex size-full items-center justify-center border-b'>
            <span className='text-muted-foreground text-3xl font-semibold'>
              {props.project.title.slice(0, 1).toUpperCase()}
            </span>
          </div>
        )}
      </div>

      <CardHeader className='gap-2 pt-4 pb-0'>
        <div className='flex items-start justify-between gap-3'>
          <div className='min-w-0'>
            <div className='mb-2 flex flex-wrap items-center gap-1.5'>
              <ProjectStatusBadge status={props.project.development_status} />
              {props.project.category && (
                <span className='text-muted-foreground truncate text-xs'>
                  {props.project.category.name}
                </span>
              )}
            </div>
            <CardTitle className='line-clamp-2 text-[0.95rem]'>
              {props.project.title}
            </CardTitle>
          </div>
          {props.project.development_status === 'recruiting' && (
            <Users
              aria-label={t('Recruiting collaborators')}
              className='text-warning mt-0.5 size-4 shrink-0'
            />
          )}
        </div>
      </CardHeader>

      <CardContent className='flex flex-1 flex-col gap-3 pt-2'>
        <p className='text-muted-foreground line-clamp-2 min-h-10 text-sm leading-5'>
          {props.project.summary}
        </p>

        {(techStack.length > 0 || tags.length > 0) && (
          <div className='flex flex-wrap gap-1.5'>
            {techStack.map((item) => (
              <Badge key={item} variant='outline' className='font-normal'>
                {item}
              </Badge>
            ))}
            {tags.map((item) => (
              <Badge
                key={`tag-${item}`}
                variant='ghost'
                className='text-muted-foreground font-normal'
              >
                #{item}
              </Badge>
            ))}
          </div>
        )}
      </CardContent>

      <CardFooter className='justify-between gap-3 py-3'>
        <ProjectMemberAvatars members={props.project.members} />
        <div className='text-muted-foreground ml-auto flex items-center gap-3 text-xs'>
          <span className='inline-flex items-center gap-1'>
            <Heart aria-hidden='true' className='size-3.5' />
            {formatCompactNumber(props.project.like_count, locale)}
          </span>
          <span className='inline-flex items-center gap-1'>
            <Eye aria-hidden='true' className='size-3.5' />
            {formatCompactNumber(props.project.view_count, locale)}
          </span>
          <span className='hidden xl:inline'>
            {formatTimestampRelative(
              props.project.updated_at,
              'seconds',
              locale
            )}
          </span>
        </div>
      </CardFooter>
    </Card>
  )
}
