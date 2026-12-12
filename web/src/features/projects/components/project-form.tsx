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
import { zodResolver } from '@hookform/resolvers/zod'
import { Link, useNavigate } from '@tanstack/react-router'
import { ArrowLeft, Check, Loader2, Save } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ErrorState } from '@/components/error-state'
import { Main } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { TagInput } from '@/components/tag-input'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { handleServerError } from '@/lib/handle-server-error'
import { useAuthStore, type AuthUser } from '@/stores/auth-store'

import {
  PROJECT_DEVELOPMENT_STATUS_OPTIONS,
  PROJECT_PUBLICATION_STATUS_LABEL_KEYS,
} from '../constants'
import {
  useCreateProjectMutation,
  useUpdateProjectMutation,
} from '../hooks/use-project-mutations'
import { useMyProjectQuery } from '../hooks/use-project-query'
import { useProjectCategoriesQuery } from '../hooks/use-projects-query'
import {
  projectFormSchema,
  projectMutationFromForm,
  splitProjectList,
  type ProjectFormValues,
} from '../lib/project-schema'
import type {
  OwnedProject,
  ProjectDevelopmentStatus,
  ProjectPublicationStatus,
} from '../types'
import {
  ProjectCoverUploader,
  ProjectScreenshotsUploader,
} from './project-image-uploader'
import { ProjectMarkdownField } from './project-markdown-field'
import { ProjectMemberEditor } from './project-member-editor'

const emptyProjectFormValues: ProjectFormValues = {
  category_id: 0,
  title: '',
  summary: '',
  description: '',
  contribution_guide: '',
  cover_image_url: '',
  repository_url: '',
  demo_url: '',
  docs_url: '',
  contact_url: '',
  tech_stack: [],
  tags: [],
  recruiting_roles: [],
  publication_status: 'draft',
  development_status: 'developing',
  members: [],
  images: [],
}

function projectToFormValues(
  project: OwnedProject,
  currentUser?: AuthUser | null
): ProjectFormValues {
  return {
    category_id: project.category_id,
    title: project.title,
    summary: project.summary,
    description: project.description,
    contribution_guide: project.contribution_guide ?? '',
    cover_image_url: project.cover_image_url ?? '',
    repository_url: project.repository_url ?? '',
    demo_url: project.demo_url ?? '',
    docs_url: project.docs_url ?? '',
    contact_url: project.contact_url ?? '',
    tech_stack: splitProjectList(project.tech_stack),
    tags: splitProjectList(project.tags),
    recruiting_roles: splitProjectList(project.recruiting_roles),
    publication_status: project.publication_status,
    development_status: project.development_status,
    members:
      project.members?.map((member, index) => ({
        user_id: member.user_id,
        status: member.status,
        name: member.name,
        student_id:
          member.student_id ||
          (currentUser && member.user_id === currentUser.id
            ? currentUser.student_id || currentUser.username
            : ''),
        role: member.role,
        avatar_url: member.avatar_url,
        profile_url: member.profile_url,
        sort_order: member.sort_order || index + 1,
      })) ?? [],
    images:
      project.images?.map((image, index) => ({
        url: image.url,
        sort_order: image.sort_order || index + 1,
      })) ?? [],
  }
}

type ProjectFormProps = {
  mode: 'create' | 'edit'
  projectId?: number
}

function ProjectFormPage(props: { children: React.ReactNode }) {
  return (
    <Main>
      <div className='min-h-0 flex-1 overflow-y-auto'>
        <PageTransition className='mx-auto w-full max-w-5xl px-3 py-6 sm:px-6 sm:py-8'>
          {props.children}
        </PageTransition>
      </div>
    </Main>
  )
}

export function ProjectForm(props: ProjectFormProps) {
  const { t } = useTranslation()
  const projectQuery = useMyProjectQuery(props.projectId, props.mode === 'edit')

  if (props.mode === 'edit' && projectQuery.isLoading) {
    return (
      <ProjectFormPage>
        <div className='space-y-4'>
          <Skeleton className='h-8 w-56' />
          <Skeleton className='h-[620px] w-full rounded-xl' />
        </div>
      </ProjectFormPage>
    )
  }

  if (props.mode === 'edit' && (projectQuery.isError || !projectQuery.data)) {
    return (
      <ProjectFormPage>
        <ErrorState
          title={t('Unable to load project')}
          description={
            projectQuery.error instanceof Error
              ? projectQuery.error.message
              : undefined
          }
          onRetry={() => void projectQuery.refetch()}
          action={
            <Button variant='outline' render={<Link to='/projects' />}>
              {t('Back to projects')}
            </Button>
          }
        />
      </ProjectFormPage>
    )
  }

  return (
    <ProjectFormEditor
      mode={props.mode}
      projectId={props.projectId}
      project={projectQuery.data}
    />
  )
}

function ProjectFormEditor(props: {
  mode: 'create' | 'edit'
  projectId?: number
  project?: OwnedProject
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const user = useAuthStore((state) => state.auth.user)
  const [currentStep, setCurrentStep] = useState(0)
  const categoriesQuery = useProjectCategoriesQuery()
  const categories = categoriesQuery.data ?? []
  const createMutation = useCreateProjectMutation()
  const updateMutation = useUpdateProjectMutation()
  const defaultValues = useMemo(
    () =>
      props.project
        ? projectToFormValues(props.project, user)
        : emptyProjectFormValues,
    [props.project, user]
  )
  const form = useForm<ProjectFormValues>({
    resolver: zodResolver(projectFormSchema),
    defaultValues,
  })

  const steps = [
    {
      title: t('Basics'),
      description: t('Name, category, and first impression.'),
    },
    {
      title: t('Content'),
      description: t('Describe the project and add screenshots.'),
    },
    {
      title: t('Development'),
      description: t('Share progress, roles, and the team.'),
    },
    {
      title: t('Links and contact'),
      description: t('Connect the project to its sources and people.'),
    },
  ]
  const stepFields: Array<Array<keyof ProjectFormValues>> = [
    [
      'category_id',
      'title',
      'summary',
      'cover_image_url',
      'tech_stack',
      'tags',
    ],
    ['description', 'contribution_guide', 'images'],
    ['development_status', 'recruiting_roles', 'members'],
    [
      'repository_url',
      'demo_url',
      'docs_url',
      'contact_url',
      'publication_status',
    ],
  ]
  const isSaving = createMutation.isPending || updateMutation.isPending
  const selectedDevelopmentStatus = PROJECT_DEVELOPMENT_STATUS_OPTIONS.find(
    (option) => option.value === form.watch('development_status')
  )
  const selectedPublicationStatus =
    PROJECT_PUBLICATION_STATUS_LABEL_KEYS[form.watch('publication_status')]

  const goNext = async () => {
    const valid = await form.trigger(stepFields[currentStep])
    if (valid) setCurrentStep((step) => Math.min(step + 1, steps.length - 1))
  }

  const navigationActions = () => {
    if (currentStep < steps.length - 1) {
      return (
        <Button type='button' onClick={() => void goNext()}>
          {t('Next')}
        </Button>
      )
    }
    if (props.mode === 'create') {
      return (
        <>
          <Button
            type='button'
            variant='outline'
            disabled={isSaving}
            onClick={() => submit('draft')}
          >
            <Save aria-hidden='true' />
            {t('Save draft')}
          </Button>
          <Button
            type='button'
            disabled={isSaving}
            onClick={() => submit('published')}
          >
            {isSaving ? (
              <Loader2 aria-hidden='true' className='animate-spin' />
            ) : (
              <Check aria-hidden='true' />
            )}
            {t('Publish project')}
          </Button>
        </>
      )
    }
    return (
      <Button type='button' disabled={isSaving} onClick={() => submit()}>
        {isSaving ? (
          <Loader2 aria-hidden='true' className='animate-spin' />
        ) : (
          <Save aria-hidden='true' />
        )}
        {t('Save changes')}
      </Button>
    )
  }

  const submit = (publicationStatus?: ProjectPublicationStatus) => {
    void form.handleSubmit(async (values) => {
      try {
        const request = {
          ...projectMutationFromForm(values),
          publication_status: publicationStatus ?? values.publication_status,
        }
        if (props.mode === 'create') {
          const created = await createMutation.mutateAsync(request)
          toast.success(t('Project saved'))
          navigate({
            to: '/projects/$projectId',
            params: { projectId: String(created.id) },
          })
          return
        }
        if (!props.projectId) return
        await updateMutation.mutateAsync({
          projectId: props.projectId,
          request,
        })
        toast.success(t('Project updated'))
        navigate({
          to: '/projects/$projectId',
          params: { projectId: String(props.projectId) },
        })
      } catch (error) {
        handleServerError(error)
      }
    })()
  }

  return (
    <ProjectFormPage>
      <Button
        variant='ghost'
        size='sm'
        className='-ml-2'
        render={<Link to='/projects' />}
      >
        <ArrowLeft aria-hidden='true' />
        {t('Back to projects')}
      </Button>

      <div className='mt-4 flex flex-wrap items-end justify-between gap-3'>
        <div>
          <h1 className='text-3xl font-semibold tracking-tight'>
            {props.mode === 'create'
              ? t('Publish a project')
              : t('Edit project')}
          </h1>
          <p className='text-muted-foreground mt-2 text-sm'>
            {t(
              'Save your work as a draft or publish it to the project square.'
            )}
          </p>
        </div>
        {props.mode === 'create' && (
          <Button
            type='button'
            variant='outline'
            disabled={isSaving}
            onClick={() => submit('draft')}
          >
            <Save aria-hidden='true' />
            {t('Save draft')}
          </Button>
        )}
      </div>

      <ol className='mt-6 grid gap-2 sm:grid-cols-4'>
        {steps.map((step, index) => {
          const active = index === currentStep
          const complete = index < currentStep
          return (
            <li
              key={step.title}
              className={
                active
                  ? 'border-primary bg-primary/5 ring-primary/15 rounded-xl border p-3 ring-2'
                  : 'rounded-xl border p-3'
              }
            >
              <div className='flex items-start gap-2'>
                <span
                  className={
                    active || complete
                      ? 'bg-primary text-primary-foreground flex size-6 shrink-0 items-center justify-center rounded-md text-xs font-semibold'
                      : 'text-muted-foreground flex size-6 shrink-0 items-center justify-center rounded-md border text-xs font-semibold'
                  }
                >
                  {complete ? (
                    <Check aria-hidden='true' className='size-3.5' />
                  ) : (
                    index + 1
                  )}
                </span>
                <div>
                  <p className='text-sm font-medium'>{step.title}</p>
                  <p className='text-muted-foreground mt-0.5 text-xs'>
                    {step.description}
                  </p>
                </div>
              </div>
            </li>
          )
        })}
      </ol>

      <Form {...form}>
        <form
          className='mt-6'
          onSubmit={(event) => {
            event.preventDefault()
            if (currentStep === steps.length - 1) submit()
          }}
        >
          <Card>
            <CardHeader>
              <CardTitle>{steps[currentStep].title}</CardTitle>
              <CardDescription>
                {steps[currentStep].description}
              </CardDescription>
            </CardHeader>
            <CardContent className='space-y-5'>
              {currentStep === 0 && (
                <>
                  <FormField
                    control={form.control}
                    name='category_id'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Category')}</FormLabel>
                        <Select
                          value={field.value > 0 ? String(field.value) : ''}
                          onValueChange={(value) =>
                            field.onChange(Number(value))
                          }
                        >
                          <FormControl>
                            <SelectTrigger className='w-full'>
                              <SelectValue>
                                {categories.find(
                                  (category) => category.id === field.value
                                )?.name ?? t('Select a category')}
                              </SelectValue>
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {categories.map((category) => (
                              <SelectItem
                                key={category.id}
                                value={String(category.id)}
                              >
                                {category.name}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='title'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Project name')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            placeholder={t('A short, memorable name')}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='summary'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Summary')}</FormLabel>
                        <FormControl>
                          <Textarea
                            {...field}
                            placeholder={t(
                              'Explain what the project does in one or two sentences.'
                            )}
                            className='min-h-24'
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='cover_image_url'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Cover image')}</FormLabel>
                        <FormControl>
                          <ProjectCoverUploader
                            value={field.value || undefined}
                            onChange={(value) => field.onChange(value ?? '')}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='tech_stack'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Technology stack')}</FormLabel>
                        <FormControl>
                          <TagInput
                            value={field.value}
                            onChange={(tags) =>
                              field.onChange(
                                tags.flatMap((tag) => splitProjectList(tag))
                              )
                            }
                            placeholder={t('Add a technology...')}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='tags'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Tags')}</FormLabel>
                        <FormControl>
                          <TagInput
                            value={field.value}
                            onChange={(tags) =>
                              field.onChange(
                                tags.flatMap((tag) => splitProjectList(tag))
                              )
                            }
                            placeholder={t('Add a tag...')}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </>
              )}
              {currentStep === 1 && (
                <>
                  <ProjectMarkdownField
                    form={form}
                    name='description'
                    label={t('Project introduction')}
                    placeholder={t(
                      'Describe the problem, the idea, and the current result.'
                    )}
                  />
                  <ProjectMarkdownField
                    form={form}
                    name='contribution_guide'
                    label={t('Contribution guide')}
                    placeholder={t(
                      'Explain how others can contribute, report issues, or join the team.'
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='images'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Screenshots')}</FormLabel>
                        <FormControl>
                          <ProjectScreenshotsUploader
                            value={field.value}
                            onChange={field.onChange}
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </>
              )}

              {currentStep === 2 && (
                <>
                  <FormField
                    control={form.control}
                    name='development_status'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Development status')}</FormLabel>
                        <Select
                          value={field.value}
                          onValueChange={(value) =>
                            field.onChange(value as ProjectDevelopmentStatus)
                          }
                        >
                          <FormControl>
                            <SelectTrigger className='w-full'>
                              <SelectValue>
                                {selectedDevelopmentStatus
                                  ? t(selectedDevelopmentStatus.labelKey)
                                  : ''}
                              </SelectValue>
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {PROJECT_DEVELOPMENT_STATUS_OPTIONS.map(
                              (option) => (
                                <SelectItem
                                  key={option.value}
                                  value={option.value}
                                >
                                  {t(option.labelKey)}
                                </SelectItem>
                              )
                            )}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='recruiting_roles'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Open roles')}</FormLabel>
                        <FormControl>
                          <TagInput
                            value={field.value}
                            onChange={(tags) =>
                              field.onChange(
                                tags.flatMap((tag) => splitProjectList(tag))
                              )
                            }
                            placeholder={t(
                              'Add a role you are recruiting for...'
                            )}
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Only shown while the project is recruiting.')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <ProjectMemberEditor form={form} currentUser={user} />
                </>
              )}
              {currentStep === 3 && (
                <div className='grid gap-4 sm:grid-cols-2'>
                  <FormField
                    control={form.control}
                    name='repository_url'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Repository URL')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            value={field.value ?? ''}
                            placeholder='https://github.com/...'
                          />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name='demo_url'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Live demo URL')}</FormLabel>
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
                    control={form.control}
                    name='docs_url'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Documentation URL')}</FormLabel>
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
                    control={form.control}
                    name='contact_url'
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('Contact URL')}</FormLabel>
                        <FormControl>
                          <Input
                            {...field}
                            value={field.value ?? ''}
                            placeholder='https://'
                          />
                        </FormControl>
                        <FormDescription>
                          {t('Shown only to signed-in visitors.')}
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  {props.mode === 'edit' && (
                    <FormField
                      control={form.control}
                      name='publication_status'
                      render={({ field }) => (
                        <FormItem className='sm:col-span-2'>
                          <FormLabel>{t('Visibility')}</FormLabel>
                          <Select
                            value={field.value}
                            onValueChange={(value) =>
                              field.onChange(value as ProjectPublicationStatus)
                            }
                          >
                            <FormControl>
                              <SelectTrigger className='w-full sm:max-w-xs'>
                                <SelectValue>
                                  {t(selectedPublicationStatus)}
                                </SelectValue>
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              <SelectItem value='draft'>
                                {t('Draft')}
                              </SelectItem>
                              <SelectItem value='published'>
                                {t('Published')}
                              </SelectItem>
                              <SelectItem value='unlisted'>
                                {t('Unlisted')}
                              </SelectItem>
                            </SelectContent>
                          </Select>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  )}
                </div>
              )}
            </CardContent>
          </Card>

          <div className='mt-4 flex flex-wrap items-center justify-between gap-3'>
            <Button
              type='button'
              variant='outline'
              onClick={() => setCurrentStep((step) => Math.max(0, step - 1))}
              disabled={currentStep === 0 || isSaving}
            >
              {t('Back')}
            </Button>
            <div className='flex gap-2'>{navigationActions()}</div>
          </div>
        </form>
      </Form>
    </ProjectFormPage>
  )
}
