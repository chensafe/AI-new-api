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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { AdminCategoriesTable } from '../admin/categories-table'
import { AdminOverview } from '../admin/overview'

function wrapper(client: QueryClient) {
  return function Wrapper(props: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        {props.children}
      </QueryClientProvider>
    )
  }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('project administration', () => {
  it('shows project overview counts', async () => {
    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: {
          total: 12,
          published: 7,
          draft: 3,
          unlisted: 2,
          recruiting: 4,
          likes: 20,
          views: 300,
        },
      },
    } as never)

    render(<AdminOverview />, { wrapper: wrapper(client) })

    expect(await screen.findByText('12')).toBeVisible()
    expect(screen.getByText('7')).toBeVisible()
    expect(screen.getByText('300')).toBeVisible()
  })

  it('creates a category through the administration dialog', async () => {
    const client = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
        mutations: { retry: false },
      },
    })
    vi.spyOn(api, 'get').mockResolvedValue({
      data: {
        success: true,
        data: [
          {
            id: 1,
            name: 'Tools',
            description: 'Developer tools',
            sort_order: 1,
            enabled: true,
            created_at: 1,
            updated_at: 1,
          },
        ],
      },
    } as never)
    const post = vi.spyOn(api, 'post').mockResolvedValue({
      data: {
        success: true,
        data: {
          id: 2,
          name: 'Research',
          description: '',
          sort_order: 0,
          enabled: true,
        },
      },
    } as never)

    render(<AdminCategoriesTable />, { wrapper: wrapper(client) })
    await userEvent.click(
      await screen.findByRole('button', { name: 'Create category' })
    )
    await userEvent.type(screen.getByLabelText(/Name/), 'Research')
    await userEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() =>
      expect(post).toHaveBeenCalledWith('/api/project/admin/categories', {
        name: 'Research',
        description: '',
        sort_order: 0,
        enabled: true,
      })
    )
  })
})
