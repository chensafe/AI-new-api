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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { MyProjects } from '../my-projects'
import type { OwnedProject } from '../types'

const project: OwnedProject = {
  id: 8,
  owner_id: 1,
  category_id: 1,
  title: 'My Campus Project',
  summary: 'A project summary.',
  description: 'Description',
  contribution_guide: '',
  publication_status: 'draft',
  development_status: 'developing',
  tech_stack: 'Go',
  tags: 'tools',
  recruiting_roles: '',
  like_count: 2,
  view_count: 8,
  created_at: 1,
  updated_at: 1,
  category: { id: 1, name: 'Tools', description: '', sort_order: 1 },
  members: [],
  images: [],
}

async function renderMyProjects() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  })
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/projects/mine') {
      return {
        data: {
          success: true,
          data: { items: [project], total: 1, page: 1, page_size: 12 },
        },
      } as never
    }
    throw new Error(`Unexpected API request: ${url}`)
  })
  const root = createRootRoute()
  const route = createRoute({
    getParentRoute: () => root,
    path: '/projects/mine',
    component: MyProjects,
  })
  const newProject = createRoute({
    getParentRoute: () => root,
    path: '/projects/new',
    component: () => null,
  })
  const detail = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: () => null,
  })
  const edit = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/edit',
    component: () => null,
  })
  const router = createRouter({
    routeTree: root.addChildren([route, newProject, detail, edit]),
    history: createMemoryHistory({ initialEntries: ['/projects/mine'] }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('my projects', () => {
  it('renders owned projects with status and actions', async () => {
    await renderMyProjects()

    expect(await screen.findByText('My Campus Project')).toBeVisible()
    expect(screen.getByText('Draft')).toBeVisible()
    expect(
      screen.getByRole('button', { name: 'Open project actions' })
    ).toBeVisible()
    expect(
      screen.getByRole('button', { name: /Publish project/ })
    ).toBeVisible()
  })
})
