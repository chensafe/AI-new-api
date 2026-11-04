import {
  Link,
  useLocation,
  useNavigate,
  useParams,
} from '@tanstack/react-router'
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
*/ import {
  ArrowLeft,
  CalendarDays,
  Eye,
  Heart,
  Pencil,
  Trash2,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { ErrorState } from '@/components/error-state'
import { PublicLayout } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Markdown } from '@/components/ui/markdown'
import { Skeleton } from '@/components/ui/skeleton'
import { toIntlLocale } from '@/i18n/languages'
import { formatCompactNumber, formatTimestampRelative } from '@/lib/format'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { PROJECT_PUBLICATION_STATUS_LABEL_KEYS } from '../constants'
import {
  useDeleteProjectMutation,
  useLikeProjectMutation,
  useUnlikeProjectMutation,
  useUpdateProjectMutation,
} from '../hooks/use-project-mutations'
import { useProjectQuery } from '../hooks/use-project-query'
import { splitProjectList } from '../lib/project-schema'
import { ProjectCollaboration } from './project-collaboration'
import { ProjectGallery } from './project-gallery'
import { ProjectLinks } from './project-links'
import { ProjectStatusBadge } from './project-status-badge'

export function ProjectDetails() {
  const { t, i18n } = useTranslation()
  const params = useParams({ from: '/projects/$projectId/' })
  const navigate = useNavigate()
  const location = useLocation({ select: (current) => current.href })
  const projectId = Number(params.projectId)
  const validId = Number.isInteger(projectId) && projectId > 0
  const query = useProjectQuery(projectId, validId)
  const user = useAuthStore((state) => state.auth.user)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const likeMutation = useLikeProjectMutation()
  const unlikeMutation = useUnlikeProjectMutation()
  const updateMutation = useUpdateProjectMutation()
  const deleteMutation = useDeleteProjectMutation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const project = query.data

  const signIn = () => {
    navigate({ to: '/sign-in', search: { redirect: location } })
  }

  if (!validId) {
    return (
      <ProjectError
        title={t('Invalid project')}
        description={t('The project address is not valid.')}
      />
    )
  }

  if (query.isLoading) {
    return <ProjectDetailsSkeleton />
  }

  if (query.isError || !project) {
    return (
      <ProjectError
        title={t('Project not found')}
        description={
          query.error instanceof Error
            ? query.error.message
            : t('This project may have been removed or is not public.')
        }
        onRetry={() => void query.refetch()}
      />
    )
  }

  const liked = Boolean(project.liked_by_me)
  const canManage =
    Boolean(user) &&
    Boolean(user?.id === project.owner?.id || (user?.role ?? 0) >= ROLE.ADMIN)
  const canViewContact = Boolean(user)
  const techStack = splitProjectList(project.tech_stack)
  const tags = splitProjectList(project.tags)
  const likePending = likeMutation.isPending || unlikeMutation.isPending

  const toggleLike = () => {
    if (!user) {
      signIn()
      return
    }
    if (liked) {
      unlikeMutation.mutate(project.id)
    } else {
      likeMutation.mutate(project.id)
    }
  }

  const unlist = () => {
    updateMutation.mutate(
      {
        projectId: project.id,
        request: { publication_status: 'unlisted' },
      },
      {
        onSuccess: () => toast.success(t('Project unlisted')),
      }
    )
  }

  const confirmDelete = () => {
    deleteMutation.mutate(project.id, {
      onSuccess: () => {
        setDeleteOpen(false)
        toast.success(t('Project deleted'))
        navigate({ to: '/projects' })
      },
    })
  }
  return (
    <PublicLayout showMainContainer={false}>
      <div className='bg-muted/20 border-b'>
        <header className='mx-auto w-full max-w-[1280px] px-3 pt-20 pb-7 sm:px-6 sm:pt-24 xl:px-8'>
          <Button
            variant='ghost'
            size='sm'
            className='-ml-2'
            render={<Link to='/projects' />}
          >
            <ArrowLeft aria-hidden='true' />
            {t('Back to projects')}
          </Button>

          <div className='mt-4 flex flex-col gap-6 lg:flex-row lg:items-start lg:justify-between'>
            <div className='min-w-0'>
              <div className='flex flex-wrap items-center gap-2'>
                <ProjectStatusBadge status={project.development_status} />
                {project.publication_status !== 'published' && (
                  <Badge variant='warning'>
                    {t(
                      PROJECT_PUBLICATION_STATUS_LABEL_KEYS[
                        project.publication_status
                      ]
                    )}
                  </Badge>
                )}
                {project.category && (
                  <Badge variant='outline'>{project.category.name}</Badge>
                )}
              </div>
              <h1 className='mt-3 text-[clamp(1.9rem,4vw,3rem)] leading-tight font-semibold tracking-tight'>
                {project.title}
              </h1>
              <p className='text-muted-foreground mt-3 max-w-3xl text-base leading-7'>
                {project.summary}
              </p>
              <div className='text-muted-foreground mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm'>
                {project.owner && (
                  <span>
                    {t('By {{name}}', { name: project.owner.display_name })}
                  </span>
                )}
                <span className='inline-flex items-center gap-1.5'>
                  <CalendarDays aria-hidden='true' className='size-4' />
                  {formatTimestampRelative(
                    project.updated_at,
                    'seconds',
                    locale
                  )}
                </span>
                <span className='inline-flex items-center gap-1.5'>
                  <Eye aria-hidden='true' className='size-4' />
                  {formatCompactNumber(project.view_count, locale)}
                </span>
              </div>
            </div>

            <Button
              type='button'
              variant={liked ? 'default' : 'outline'}
              aria-pressed={liked}
              disabled={likePending}
              onClick={toggleLike}
              className='shrink-0 gap-1.5'
            >
              <Heart
                aria-hidden='true'
                className={liked ? 'fill-current' : undefined}
              />
              {liked ? t('Liked') : t('Like')}
              <span>{formatCompactNumber(project.like_count, locale)}</span>
            </Button>
          </div>

          <div className='mt-5'>
            <ProjectLinks project={project} />
          </div>
        </header>
      </div>
      <PageTransition className='mx-auto grid w-full max-w-[1280px] gap-6 px-3 py-7 sm:px-6 sm:py-9 lg:grid-cols-[minmax(0,1fr)_320px] xl:px-8'>
        <main className='min-w-0 space-y-5'>
          {project.cover_image_url && (
            <div className='bg-muted overflow-hidden rounded-xl border'>
              <img
                src={project.cover_image_url}
                alt=''
                className='aspect-[2/1] w-full object-cover'
              />
            </div>
          )}

          <section className='bg-card rounded-xl border p-5 sm:p-7'>
            <h2 className='text-lg font-semibold'>{t('About this project')}</h2>
            {project.description ? (
              <Markdown className='mt-3'>{project.description}</Markdown>
            ) : (
              <p className='text-muted-foreground mt-3 text-sm'>
                {t('No project description was provided.')}
              </p>
            )}
          </section>

          {project.contribution_guide && (
            <section className='bg-card rounded-xl border p-5 sm:p-7'>
              <h2 className='text-lg font-semibold'>{t('Contributing')}</h2>
              <Markdown className='mt-3'>{project.contribution_guide}</Markdown>
            </section>
          )}

          <ProjectGallery images={project.images} />
        </main>

        <aside className='space-y-4'>
          <Card>
            <CardHeader>
              <CardTitle>{t('Project details')}</CardTitle>
            </CardHeader>
            <CardContent className='space-y-4'>
              <div className='grid grid-cols-[auto_1fr] gap-x-3 gap-y-2 text-sm'>
                <span className='text-muted-foreground'>
                  {t('Development status')}
                </span>
                <span className='justify-self-end'>
                  <ProjectStatusBadge status={project.development_status} />
                </span>
                {project.category && (
                  <>
                    <span className='text-muted-foreground'>
                      {t('Category')}
                    </span>
                    <span className='justify-self-end'>
                      {project.category.name}
                    </span>
                  </>
                )}
                <span className='text-muted-foreground'>
                  {t('Last updated')}
                </span>
                <span className='justify-self-end'>
                  {formatTimestampRelative(
                    project.updated_at,
                    'seconds',
                    locale
                  )}
                </span>
              </div>

              {techStack.length > 0 && (
                <div>
                  <p className='text-muted-foreground mb-2 text-xs font-medium uppercase'>
                    {t('Technology')}
                  </p>
                  <div className='flex flex-wrap gap-1.5'>
                    {techStack.map((item) => (
                      <Badge key={item} variant='outline'>
                        {item}
                      </Badge>
                    ))}
                  </div>
                </div>
              )}

              {tags.length > 0 && (
                <div>
                  <p className='text-muted-foreground mb-2 text-xs font-medium uppercase'>
                    {t('Tags')}
                  </p>
                  <div className='flex flex-wrap gap-1.5'>
                    {tags.map((item) => (
                      <Badge key={item} variant='ghost'>
                        #{item}
                      </Badge>
                    ))}
                  </div>
                </div>
              )}
            </CardContent>
          </Card>
          <ProjectCollaboration
            members={project.members}
            recruitingRoles={project.recruiting_roles}
            contactUrl={project.contact_url}
            canViewContact={canViewContact}
            onLogin={signIn}
          />

          {canManage && (
            <Card>
              <CardHeader>
                <CardTitle>{t('Manage project')}</CardTitle>
              </CardHeader>
              <CardContent className='flex flex-col gap-2'>
                <Button
                  variant='outline'
                  render={
                    <Link
                      to='/projects/$projectId/edit'
                      params={{ projectId: String(project.id) }}
                    />
                  }
                >
                  <Pencil aria-hidden='true' />
                  {t('Edit project')}
                </Button>
                {project.publication_status === 'published' && (
                  <Button
                    variant='outline'
                    onClick={unlist}
                    disabled={updateMutation.isPending}
                  >
                    {t('Unlist project')}
                  </Button>
                )}
                <Button
                  variant='destructive'
                  onClick={() => setDeleteOpen(true)}
                >
                  <Trash2 aria-hidden='true' />
                  {t('Delete project')}
                </Button>
              </CardContent>
            </Card>
          )}
        </aside>
      </PageTransition>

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
        handleConfirm={confirmDelete}
      />
    </PublicLayout>
  )
}

function ProjectDetailsSkeleton() {
  return (
    <PublicLayout showMainContainer={false}>
      <PageTransition className='mx-auto w-full max-w-[1280px] px-3 pt-24 pb-10 sm:px-6 xl:px-8'>
        <Skeleton className='h-4 w-28' />
        <Skeleton className='mt-5 h-10 w-2/3' />
        <Skeleton className='mt-4 h-5 w-full max-w-2xl' />
        <div className='mt-8 grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]'>
          <Skeleton className='h-[560px] w-full rounded-xl' />
          <Skeleton className='h-[420px] w-full rounded-xl' />
        </div>
      </PageTransition>
    </PublicLayout>
  )
}

function ProjectError(props: {
  title: string
  description: string
  onRetry?: () => void
}) {
  const { t } = useTranslation()
  return (
    <PublicLayout showMainContainer={false}>
      <div className='mx-auto w-full max-w-3xl px-4 pt-24'>
        <ErrorState
          title={props.title}
          description={props.description}
          onRetry={props.onRetry}
          action={
            <Button variant='outline' render={<Link to='/projects' />}>
              {t('Back to projects')}
            </Button>
          }
        />
      </div>
    </PublicLayout>
  )
}
