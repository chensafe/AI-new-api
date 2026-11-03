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
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { toast } from 'sonner'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import dayjs from '@/lib/dayjs'
import { ROLE } from '@/lib/roles'
import { STATUS_QUERY_KEY } from '@/lib/status-query'
import { useAuthStore } from '@/stores/auth-store'

import { exportUserUsage } from '../../api'
import { ExportUserUsageDialog } from '../dialogs/export-user-usage-dialog'
import { UsageLogsProvider } from '../usage-logs-provider'

vi.mock('../../api', () => ({
  exportUserUsage: vi.fn(),
}))

const createObjectURL = vi.fn((_blob: Blob) => 'blob:user-usage')

beforeEach(() => {
  Object.defineProperty(URL, 'createObjectURL', {
    configurable: true,
    value: createObjectURL,
  })
  Object.defineProperty(URL, 'revokeObjectURL', {
    configurable: true,
    value: vi.fn(),
  })
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
  Reflect.deleteProperty(URL, 'createObjectURL')
  Reflect.deleteProperty(URL, 'revokeObjectURL')
  useAuthStore.getState().auth.reset()
})

function renderDialog(role: number) {
  useAuthStore.setState((state) => ({
    auth: {
      ...state.auth,
      user: { id: 7, username: 'admin', role },
      accessToken: 'test-token',
      accessExpiresAt: Math.floor(Date.now() / 1000) + 3600,
    },
  }))
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, staleTime: Infinity } },
  })
  queryClient.setQueryData(STATUS_QUERY_KEY, { log_max_range_days: 365 })
  const root = createRootRoute()
  const auth = createRoute({ getParentRoute: () => root, id: '_authenticated' })
  const logs = createRoute({
    getParentRoute: () => auth,
    path: '/usage-logs/$section',
    component: () => (
      <UsageLogsProvider>
        <ExportUserUsageDialog />
      </UsageLogsProvider>
    ),
    validateSearch: (search: Record<string, unknown>) => search,
  })
  const router = createRouter({
    routeTree: root.addChildren([auth.addChildren([logs])]),
    history: createMemoryHistory({
      initialEntries: ['/usage-logs/common'],
    }),
  })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
}

describe('ExportUserUsageDialog', () => {
  it('hides the administrator-only export from regular users', async () => {
    renderDialog(ROLE.USER)

    await waitFor(() =>
      expect(
        screen.queryByRole('button', { name: 'Export user usage' })
      ).toBeNull()
    )
  })

  it('defaults to the current calendar month and exports a custom range as CSV', async () => {
    vi.mocked(exportUserUsage).mockResolvedValue([
      {
        user_id: 2,
        name: '张三',
        student_id: '2401170103',
        input_tokens: 100,
        cache_hit_tokens: 30,
        output_tokens: 20,
        total_tokens: 120,
      },
      {
        user_id: 3,
        name: '李四',
        student_id: '2401170104',
        input_tokens: 50,
        cache_hit_tokens: 0,
        output_tokens: 10,
        total_tokens: 60,
      },
    ])
    const success = vi.spyOn(toast, 'success')
    const user = userEvent.setup()
    renderDialog(ROLE.ADMIN)

    await user.click(
      await screen.findByRole('button', { name: 'Export user usage' })
    )
    const dialog = screen.getByRole('dialog')
    const now = new Date()
    const monthStart = new Date(now.getFullYear(), now.getMonth(), 1)
    const nextMonthStart = new Date(now.getFullYear(), now.getMonth() + 1, 1)
    const defaultRangeButton = screen.getByRole('button', {
      name: `${dayjs(monthStart).format('YYYY-MM-DD HH:mm:ss')} ~ ${dayjs(nextMonthStart).format('YYYY-MM-DD HH:mm:ss')}`,
    })
    expect(defaultRangeButton).toBeVisible()
    await user.click(defaultRangeButton)
    expect(screen.getByLabelText('Start Time')).toHaveValue(
      dayjs(monthStart).format('YYYY-MM-DDTHH:mm')
    )
    expect(screen.getByLabelText('End Time')).toHaveValue(
      dayjs(nextMonthStart).format('YYYY-MM-DDTHH:mm')
    )

    fireEvent.change(screen.getByLabelText('Start Time'), {
      target: { value: '2026-10-01T00:00' },
    })
    fireEvent.change(screen.getByLabelText('End Time'), {
      target: { value: '2026-11-01T00:00' },
    })
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    await user.click(within(dialog).getByRole('button', { name: 'Export' }))

    await waitFor(() => expect(createObjectURL).toHaveBeenCalledTimes(1))
    expect(exportUserUsage).toHaveBeenCalledWith(
      {
        start_timestamp: Math.floor(
          new Date('2026-10-01T00:00:00').getTime() / 1000
        ),
        end_timestamp: Math.floor(
          new Date('2026-11-01T00:00:00').getTime() / 1000
        ),
      },
      expect.any(AbortSignal)
    )
    const file = createObjectURL.mock.calls[0][0]
    const text = await file.text()
    expect(text).toContain('"Statistics start time","2026-10-01 00:00:00"')
    expect(text).toContain('"Statistics end time","2026-11-01 00:00:00"')
    expect(text).toContain(
      '"User ID","Name","Student ID","Input Tokens","Cache Hits","Output Tokens","Total Tokens"'
    )
    expect(text).toContain('"2","张三","2401170103","100","30","20","120"')
    expect(success).toHaveBeenCalledWith('Exported usage for 2 users')
  })
})
