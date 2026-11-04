import { Link, useNavigate } from '@tanstack/react-router'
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
import { FolderGit2, FolderKanban, Plus, Telescope } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PublicLayout } from '@/components/layout'
import { PageTransition } from '@/components/page-transition'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth-store'

import { ProjectGridSkeleton } from './components/loading-skeleton'
import { ProjectCardGrid } from './components/project-card-grid'
import { ProjectCategoryTabs } from './components/project-category-tabs'
import { ProjectFilterSheet } from './components/project-filter-sheet'
import { ProjectPagination } from './components/project-pagination'
import { ProjectSearch } from './components/project-search'
import { ProjectToolbar } from './components/project-toolbar'
import { PROJECTS_DEFAULT_PAGE_SIZE } from './constants'
import { useProjectFilters } from './hooks/use-project-filters'
import {
  useProjectCategoriesQuery,
  useProjectsQuery,
} from './hooks/use-projects-query'

export function Projects() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { auth } = useAuthStore()
  const filters = useProjectFilters()
  const [filtersOpen, setFiltersOpen] = useState(false)
  const projectsQuery = useProjectsQuery(filters.query)
  const categoriesQuery = useProjectCategoriesQuery()
  const projects = projectsQuery.data?.items ?? []
  const total = projectsQuery.data?.total ?? 0
  const page = projectsQuery.data?.page ?? filters.search.page ?? 1

  const startPublishing = () => {
    if (auth.user) {
      navigate({ to: '/projects/new' })
      return
    }
    navigate({
      to: '/sign-in',
      search: { redirect: '/projects/new' },
    })
  }

  let projectContent: ReactNode
  if (projectsQuery.isLoading) {
    projectContent = <ProjectGridSkeleton />
  } else if (projectsQuery.isError) {
    projectContent = (
      <ErrorState
        title={t('Unable to load projects')}
        description={
          projectsQuery.error instanceof Error
            ? projectsQuery.error.message
            : undefined
        }
        onRetry={() => void projectsQuery.refetch()}
        action={
          <Button
            type='button'
            variant='outline'
            onClick={filters.clearFilters}
          >
            {t('Clear filters')}
          </Button>
        }
      />
    )
  } else if (projects.length === 0) {
    projectContent = (
      <EmptyState
        icon={FolderGit2}
        title={t('No projects found')}
        description={
          filters.search.search
            ? t(
                'No projects match "{{query}}". Try a different search or filter.',
                {
                  query: filters.search.search,
                }
              )
            : t('No projects match the current filters.')
        }
        action={
          filters.hasActiveFilters || filters.search.search ? (
            <Button
              type='button'
              variant='outline'
              onClick={filters.clearFilters}
            >
              {t('Clear filters')}
            </Button>
          ) : (
            <Button type='button' onClick={startPublishing}>
              {t('Publish the first project')}
            </Button>
          )
        }
      />
    )
  } else {
    projectContent = (
      <>
        <ProjectCardGrid projects={projects} />
        <ProjectPagination
          page={page}
          pageSize={PROJECTS_DEFAULT_PAGE_SIZE}
          total={total}
          onPageChange={filters.setPage}
        />
      </>
    )
  }

  return (
    <PublicLayout showMainContainer={false}>
      <div className='bg-muted/20 border-b'>
        <header className='mx-auto w-full max-w-[1280px] px-3 pt-20 pb-3 sm:px-6 sm:pt-24 xl:px-8'>
          <div className='flex flex-col gap-5 md:flex-row md:items-end md:justify-between'>
            <div>
              <Badge variant='outline' className='mb-3 gap-1.5'>
                <Telescope aria-hidden='true' />
                {t('Explore')}
              </Badge>
              <h1 className='text-[clamp(1.8rem,4vw,2.7rem)] leading-tight font-semibold tracking-tight'>
                {t('Project Square')}
              </h1>
              <p className='text-muted-foreground mt-2 max-w-2xl text-sm leading-6 sm:text-base'>
                {t(
                  'Discover projects from the community, learn how they are built, and find collaborators for your next idea.'
                )}
              </p>
            </div>
            <div className='flex w-full flex-col gap-2 sm:flex-row md:max-w-xl'>
              <ProjectSearch
                value={filters.searchInput}
                onChange={filters.setSearchInput}
                onClear={() => filters.setSearchInput('')}
              />
              {auth.user && (
                <Button
                  variant='outline'
                  className='h-10 shrink-0 gap-1.5'
                  render={<Link to='/projects/mine' />}
                >
                  <FolderKanban aria-hidden='true' />
                  {t('My projects')}
                </Button>
              )}
              <Button
                type='button'
                onClick={startPublishing}
                className='h-10 shrink-0 gap-1.5'
              >
                <Plus aria-hidden='true' />
                {t('Publish project')}
              </Button>
            </div>
          </div>

          <div className='mt-6'>
            <ProjectCategoryTabs
              categories={categoriesQuery.data ?? []}
              value={filters.search.category}
              onChange={filters.setCategory}
            />
          </div>
        </header>
      </div>

      <PageTransition className='mx-auto w-full max-w-[1280px] px-3 py-7 sm:px-6 sm:py-9 xl:px-8'>
        <ProjectToolbar
          resultCount={total}
          sort={filters.search.sort ?? 'latest'}
          onSortChange={filters.setSort}
          onOpenFilters={() => setFiltersOpen(true)}
          activeFilterCount={filters.activeFilterCount}
        />

        <div className='mt-5'>{projectContent}</div>
      </PageTransition>

      <ProjectFilterSheet
        open={filtersOpen}
        onOpenChange={setFiltersOpen}
        development={filters.search.development}
        technology={filters.search.technology}
        tag={filters.search.tag}
        onApply={filters.applyFilters}
      />
    </PublicLayout>
  )
}
