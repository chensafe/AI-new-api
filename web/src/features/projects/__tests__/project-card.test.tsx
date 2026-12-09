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
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'

import { ProjectCard } from '../components/project-card'
import type { ProjectList } from '../types'

const project: ProjectList = {
  id: 7,
  title: 'Campus Agent Toolkit',
  summary: 'A toolkit for building student-facing AI agents.',
  cover_image_url: 'https://example.com/cover.png',
  tech_stack: 'Go, React, PostgreSQL',
  tags: 'AI, education',
  publication_status: 'published',
  development_status: 'recruiting',
  like_count: 42,
  view_count: 1200,
  created_at: 1,
  updated_at: 1,
  category: {
    id: 1,
    name: 'Developer Tools',
    description: '',
    sort_order: 1,
  },
  members: [
    { id: 1, name: 'Alice', avatar_url: '', sort_order: 1 },
    { id: 2, name: 'Bob', avatar_url: '', sort_order: 2 },
  ],
}

async function renderCard(value: ProjectList) {
  const root = createRootRoute()
  const index = createRoute({
    getParentRoute: () => root,
    path: '/',
    component: () => <ProjectCard project={value} />,
  })
  const details = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: () => <div>Project details</div>,
  })
  const router = createRouter({
    routeTree: root.addChildren([index, details]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })
  await router.load()
  render(<RouterProvider router={router} />)
  return router
}

describe('project card', () => {
  it('renders balanced project metadata and opens the detail page by keyboard', async () => {
    const router = await renderCard(project)

    expect(screen.getByText('Campus Agent Toolkit')).toBeVisible()
    expect(
      screen.getByText('A toolkit for building student-facing AI agents.')
    ).toBeVisible()
    expect(screen.getByText('Recruiting')).toBeVisible()
    expect(screen.getByText('Developer Tools')).toBeVisible()
    expect(screen.getByText('Go')).toBeVisible()
    expect(screen.getByText('#AI')).toBeVisible()
    expect(screen.getByText('42')).toBeVisible()
    expect(screen.getByText('1.2K')).toBeVisible()

    const link = screen.getByRole('link', {
      name: 'View project Campus Agent Toolkit',
    })
    link.focus()
    await userEvent.keyboard('{Enter}')

    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/projects/7')
    )
  })

  it('keeps optional areas out of the layout when data is missing', async () => {
    const root = createRootRoute()
    const index = createRoute({
      getParentRoute: () => root,
      path: '/',
      component: () => (
        <ProjectCard
          project={{
            ...project,
            cover_image_url: undefined,
            members: [],
            tags: '',
            tech_stack: '',
          }}
        />
      ),
    })
    const details = createRoute({
      getParentRoute: () => root,
      path: '/projects/$projectId/',
      component: () => null,
    })
    const router = createRouter({
      routeTree: root.addChildren([index, details]),
      history: createMemoryHistory({ initialEntries: ['/'] }),
    })
    await router.load()
    const { container } = render(<RouterProvider router={router} />)

    expect(container.querySelector('img')).toBeNull()
    expect(screen.queryByRole('group')).not.toBeInTheDocument()
  })
})
