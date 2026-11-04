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
import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import i18n from '@/i18n/config'
import zhCN from '@/i18n/locales/zh.json'
import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { ProjectForm } from '../components/project-form'

async function renderCreateForm() {
  useAuthStore.getState().auth.setUser({
    id: 1,
    username: 'alice',
    display_name: 'Alice',
    student_id: undefined,
    role: 1,
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  client.setQueryData(['status'], {
    system_name: 'New API',
    logo: '',
    HeaderNavModules: '',
  })
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/project-categories') {
      return {
        data: {
          success: true,
          data: [{ id: 1, name: 'Tools', description: '', sort_order: 1 }],
        },
      } as never
    }
    throw new Error(`Unexpected API request: ${url}`)
  })
  const post = vi.spyOn(api, 'post').mockResolvedValue({
    data: {
      success: true,
      data: {
        id: 8,
        owner_id: 1,
        category_id: 1,
        title: 'New Project',
        summary: 'Project summary',
        description: '',
        contribution_guide: '',
        publication_status: 'published',
        development_status: 'developing',
        tech_stack: '',
        tags: '',
        recruiting_roles: '',
        like_count: 0,
        view_count: 0,
        created_at: 1,
        updated_at: 1,
        members: [],
        images: [],
      },
    },
  } as never)

  const root = createRootRoute()
  const createProjectRoute = createRoute({
    getParentRoute: () => root,
    path: '/projects/new',
    component: () => <ProjectForm mode='create' />,
  })
  const details = createRoute({
    getParentRoute: () => root,
    path: '/projects/$projectId/',
    component: () => <div>Created project</div>,
  })
  const router = createRouter({
    routeTree: root.addChildren([createProjectRoute, details]),
    history: createMemoryHistory({ initialEntries: ['/projects/new'] }),
  })
  await router.load()
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return { post, router }
}

afterEach(async () => {
  await i18n.changeLanguage('en')
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset()
})

describe('project form', () => {
  it('validates required basics, preserves values between steps, and publishes', async () => {
    const { post, router } = await renderCreateForm()
    const next = await screen.findByRole('button', { name: 'Next' })

    await userEvent.click(next)
    expect(
      (await screen.findAllByText('Select a category')).length
    ).toBeGreaterThan(0)
    expect(screen.getByText('Project title is required')).toBeVisible()

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Tools' }))
    await userEvent.type(
      screen.getByRole('textbox', { name: 'Project name' }),
      'New Project'
    )
    await userEvent.type(
      screen.getByRole('textbox', { name: 'Summary' }),
      'Project summary'
    )
    const technologyInput = screen.getByPlaceholderText('Add a technology...')
    await userEvent.click(technologyInput)
    await userEvent.paste('React, Go')
    await userEvent.tab()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect((await screen.findAllByText('Content')).length).toBeGreaterThan(0)

    await userEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(screen.getByRole('textbox', { name: 'Project name' })).toHaveValue(
      'New Project'
    )
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect((await screen.findAllByText('Development')).length).toBeGreaterThan(
      0
    )
    await userEvent.click(screen.getByRole('button', { name: 'Add me' }))
    expect(await screen.findByText('Site member')).toBeVisible()
    await userEvent.click(screen.getByRole('button', { name: 'Next' }))
    expect(
      (await screen.findAllByText('Links and contact')).length
    ).toBeGreaterThan(0)

    await userEvent.click(
      screen.getByRole('button', { name: 'Publish project' })
    )

    await waitFor(() =>
      expect(post).toHaveBeenCalledWith(
        '/api/projects',
        expect.objectContaining({
          category_id: 1,
          title: 'New Project',
          summary: 'Project summary',
          tech_stack: ['React', 'Go'],
          publication_status: 'published',
          members: expect.arrayContaining([
            expect.objectContaining({
              user_id: 1,
              name: 'Alice',
              student_id: 'alice',
            }),
          ]),
        })
      )
    )
    await waitFor(() =>
      expect(router.state.location.pathname).toBe('/projects/8')
    )
  })

  it('renders without a duplicate public header inside authenticated content', async () => {
    await renderCreateForm()

    expect(
      await screen.findByRole('heading', { name: 'Publish a project' })
    ).toBeVisible()
    expect(screen.queryByRole('banner')).not.toBeInTheDocument()
    expect(screen.getByRole('main')).toBeVisible()
  })

  it('renders project validation messages in the active language', async () => {
    i18n.addResourceBundle('zhCN', 'translation', zhCN.translation, true, true)
    await act(() => i18n.changeLanguage('zhCN'))
    await renderCreateForm()

    await userEvent.click(await screen.findByRole('button', { name: '下一步' }))

    expect(await screen.findByText('请输入项目名称')).toBeVisible()
    expect(screen.getByText('请输入项目简介')).toBeVisible()
  })
})
