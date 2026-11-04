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
*/ import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { Projects } from '../index'
import type { ProjectList, ProjectPage } from '../types'

const project: ProjectList = {
  id: 7,
  title: 'Campus Agent Toolkit',
  summary: 'A toolkit for student-facing AI agents.',
  tech_stack: 'Go',
  tags: 'AI',
  publication_status: 'published',
  development_status: 'developing',
  like_count: 1,
  view_count: 2,
  created_at: 1,
  updated_at: 1,
  category: { id: 1, name: 'Tools', description: '', sort_order: 1 },
}

function projectPage(items: ProjectList[]): ProjectPage<ProjectList> {
  return { items, total: items.length, page: 1, page_size: 12 }
}

async function renderProjects(page: ProjectPage<ProjectList>) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  })
  client.setQueryData(['status'], {
    system_name: 'New API',
    logo: '',
    HeaderNavModules: '',
  })
  const get = vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/projects') {
      return { data: { success: true, data: page } } as never
    }
    if (url === '/api/project-categories') {
      return {
        data: {
          success: true,
          data: [
            { id: 1, name: 'Tools', description: '', sort_order: 1 },
            { id: 2, name: 'Research', description: '', sort_order: 2 },
          ],
        },
      } as never
    }
    throw new Error(`Unexpected API request: ${url}`)
  })

  const root = createRootRoute()
  const projects = createRoute({
    getParentRoute: () => root,
    path: '/projects/',
    component: Projects,
  })
  const details = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: () => null,
  })
  const newProject = createRoute({
    getParentRoute: () => root,
    path: '/projects/new',
    component: () => null,
  })
  const signIn = createRoute({
    getParentRoute: () => root,
    path: '/sign-in',
    component: () => null,
  })
  const router = createRouter({
    routeTree: root.addChildren([projects, details, newProject, signIn]),
    history: createMemoryHistory({ initialEntries: ['/projects/'] }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return { get, router }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('project listing', () => {
  it('renders categories, search, cards, and the advanced filter sheet', async () => {
    await renderProjects(projectPage([project]))

    expect(await screen.findByText('Campus Agent Toolkit')).toBeVisible()
    expect(screen.getByRole('tab', { name: 'All projects' })).toBeVisible()
    expect(screen.getByRole('tab', { name: 'Tools' })).toBeVisible()
    expect(
      screen.getByRole('searchbox', { name: 'Search projects' })
    ).toBeVisible()

    await userEvent.click(screen.getByRole('button', { name: 'Filters' }))
    expect(await screen.findByText('Filter projects')).toBeVisible()
    expect(screen.getByLabelText('Technology')).toBeVisible()
  })

  it('puts category changes in the URL and project query', async () => {
    const { get, router } = await renderProjects(projectPage([project]))
    await screen.findByText('Campus Agent Toolkit')

    await userEvent.click(screen.getByRole('tab', { name: 'Tools' }))

    await waitFor(() =>
      expect(router.state.location.search).toMatchObject({ category: 1 })
    )
    await waitFor(() =>
      expect(get).toHaveBeenCalledWith('/api/projects', {
        params: expect.objectContaining({ category_id: 1 }),
      })
    )
  })

  it('shows the empty state without leaving broken filter controls', async () => {
    await renderProjects(projectPage([]))

    expect(await screen.findByText('No projects found')).toBeVisible()
    expect(
      screen.getByRole('button', { name: 'Publish the first project' })
    ).toBeVisible()
  })
})
