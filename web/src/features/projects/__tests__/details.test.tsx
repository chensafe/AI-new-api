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
import { useAuthStore } from '@/stores/auth-store'

import { ProjectDetails } from '../components/project-details'
import type { ProjectDetail } from '../types'

const project: ProjectDetail = {
  id: 7,
  title: 'Campus Agent Toolkit',
  summary: 'A toolkit for student-facing AI agents.',
  description: '## Overview\n\nSecure agents for student teams.',
  contribution_guide: '## Contributing\n\nOpen a pull request.',
  cover_image_url: '/api/project-images/cover.png',
  repository_url: 'https://example.com/repository',
  demo_url: 'https://example.com/demo',
  docs_url: 'https://example.com/docs',
  contact_url: 'https://example.com/contact',
  tech_stack: 'Go, React',
  tags: 'AI, education',
  recruiting_roles: 'Backend maintainer',
  publication_status: 'published',
  development_status: 'recruiting',
  like_count: 5,
  view_count: 120,
  liked_by_me: false,
  created_at: 1,
  updated_at: 1,
  owner: { id: 1, display_name: 'Alice' },
  category: { id: 1, name: 'Tools', description: '', sort_order: 1 },
  members: [
    {
      id: 1,
      name: 'Alice',
      role: 'Maintainer',
      profile_url: 'https://example.com/alice',
      sort_order: 1,
    },
  ],
  images: [{ id: 1, url: '/api/project-images/screenshot.png', sort_order: 1 }],
}

async function renderDetails(data: ProjectDetail | null) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  })
  client.setQueryData(['status'], {
    system_name: 'New API',
    logo: '',
    HeaderNavModules: '',
  })
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/notice') {
      return { data: { success: true, data: '' } } as never
    }
    if (url === '/api/projects/7') {
      return {
        data: data
          ? { success: true, data }
          : { success: false, message: 'Project not found' },
      } as never
    }
    throw new Error(`Unexpected API request: ${url}`)
  })
  const root = createRootRoute()
  const details = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: ProjectDetails,
  })
  const signIn = createRoute({
    getParentRoute: () => root,
    path: '/sign-in',
    component: () => null,
  })
  const router = createRouter({
    routeTree: root.addChildren([details, signIn]),
    history: createMemoryHistory({ initialEntries: ['/projects/7'] }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return router
}

afterEach(() => {
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset()
})

describe('project details', () => {
  it('renders Markdown, links, team, and hides contact from visitors', async () => {
    await renderDetails({ ...project, contact_url: undefined })

    expect(await screen.findByText('Campus Agent Toolkit')).toBeVisible()
    expect(screen.getByText('Secure agents for student teams.')).toBeVisible()
    expect(screen.getByText('Open a pull request.')).toBeVisible()
    expect(screen.getByText('Repository').closest('a')).toHaveAttribute(
      'href',
      'https://example.com/repository'
    )
    expect(screen.getByText('Backend maintainer')).toBeVisible()
    expect(
      screen.getByText('Sign in to view the project contact details.')
    ).toBeVisible()
    expect(screen.queryByRole('link', { name: /Contact the team/ })).toBeNull()
  })

  it('sends anonymous visitors to sign in when they try to like', async () => {
    const router = await renderDetails(project)
    await screen.findByText('Campus Agent Toolkit')

    await userEvent.click(screen.getByRole('button', { name: /Like/ }))

    await waitFor(() => expect(router.state.location.pathname).toBe('/sign-in'))
  })

  it('shows contact and management controls to the signed-in owner', async () => {
    useAuthStore.getState().auth.setUser({
      id: 1,
      username: 'alice',
      display_name: 'Alice',
      role: 1,
    })
    await renderDetails({ ...project, liked_by_me: true })

    expect(
      (await screen.findByText('Contact the team')).closest('a')
    ).toHaveAttribute('href', 'https://example.com/contact')
    expect(screen.getByText('Edit project').closest('a')).toBeVisible()
    expect(screen.getByRole('button', { name: /Delete project/ })).toBeVisible()
  })
})
