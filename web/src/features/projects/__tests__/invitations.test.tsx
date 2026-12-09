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
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import {
  afterAll,
  afterEach,
  beforeAll,
  describe,
  expect,
  it,
  vi,
} from 'vitest'

import i18n from '@/i18n/config'
import en from '@/i18n/locales/en.json'
import { api } from '@/lib/api'

import { ProjectInvitationsPanel } from '../components/project-invitations-panel'
import type { ProjectInvitation } from '../types'

const getAnimationsDescriptor = Object.getOwnPropertyDescriptor(
  HTMLElement.prototype,
  'getAnimations'
)

beforeAll(() => {
  Object.defineProperty(HTMLElement.prototype, 'getAnimations', {
    configurable: true,
    value: () => [],
  })
})

afterAll(() => {
  if (getAnimationsDescriptor) {
    Object.defineProperty(
      HTMLElement.prototype,
      'getAnimations',
      getAnimationsDescriptor
    )
  } else {
    Reflect.deleteProperty(HTMLElement.prototype, 'getAnimations')
  }
})

const invitation: ProjectInvitation = {
  id: 7,
  project_id: 11,
  project_title: 'Campus Toolkit',
  project_summary: 'A shared toolkit for campus services.',
  owner_id: 3,
  owner_name: 'Alice',
  role: 'Frontend maintainer',
  created_at: 1_793_750_400,
}

async function renderPanel() {
  i18n.addResourceBundle('en', 'translation', en.translation, true, true)
  await act(() => i18n.changeLanguage('en'))
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const root = createRootRoute()
  const invitationsRoute = createRoute({
    getParentRoute: () => root,
    path: '/',
    component: () => (
      <ProjectInvitationsPanel invitations={[invitation]} loading={false} />
    ),
  })
  const projectRoute = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: () => <div>Project</div>,
  })
  const router = createRouter({
    routeTree: root.addChildren([invitationsRoute, projectRoute]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
}

afterEach(() => {
  window.localStorage.clear()
  vi.restoreAllMocks()
})

describe('project invitations', () => {
  it('requires confirmation before accepting a project invitation', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({
      data: { success: true, data: null },
    })
    await renderPanel()

    expect(await screen.findByText('Campus Toolkit')).toBeVisible()
    expect(
      screen.getByText('Invited by Alice as Frontend maintainer')
    ).toBeVisible()

    await userEvent.click(screen.getByRole('button', { name: 'Accept' }))
    expect(
      await screen.findByRole('heading', {
        name: 'Accept project invitation?',
      })
    ).toBeVisible()

    await userEvent.click(
      screen.getByRole('button', { name: 'Accept invitation' })
    )
    await waitFor(() =>
      expect(post).toHaveBeenCalledWith('/api/projects/invitations/7/accept')
    )
  })

  it('declines a project invitation through the dedicated endpoint', async () => {
    const remove = vi.spyOn(api, 'delete').mockResolvedValue({
      data: { success: true, data: null },
    })
    await renderPanel()

    await userEvent.click(
      await screen.findByRole('button', { name: 'Decline' })
    )

    await waitFor(() =>
      expect(remove).toHaveBeenCalledWith('/api/projects/invitations/7')
    )
  })
})
