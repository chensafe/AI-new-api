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
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { QuotaGrants } from '@/features/quota-grants'

beforeEach(() => {
  vi.spyOn(api, 'get').mockResolvedValue({
    data: {
      success: true,
      data: [
        { key: 'QuotaGrantEnabled', value: 'false' },
        { key: 'QuotaGrantPeriod', value: 'monthly' },
        { key: 'QuotaGrantAmount', value: '100000' },
        { key: 'QuotaGrantClearZero', value: 'false' },
      ],
    },
  })
})

test('renders the quota grant settings page', async () => {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <QuotaGrants />
    </QueryClientProvider>
  )
  expect(await screen.findByText('Scheduled Quota Grant')).toBeTruthy()

  // Regression: settings must load from the response envelope without crashing.
  // The switches stay disabled while loading; wait until data has been applied.
  const switches = await screen.findAllByRole('switch')
  await waitFor(() => {
    for (const toggle of switches) expect(toggle).not.toBeDisabled()
  })
})

test('saves enable toggle and grant amount through the option API', async () => {
  const putSpy = vi
    .spyOn(api, 'put')
    .mockResolvedValue({ data: { success: true } } as never)
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const user = userEvent.setup()
  render(
    <QueryClientProvider client={client}>
      <QuotaGrants />
    </QueryClientProvider>
  )

  const switches = await screen.findAllByRole('switch')
  await waitFor(() => expect(switches[0]).not.toBeDisabled())
  await user.click(switches[0])

  const amountInput = screen.getByRole('spinbutton')
  await user.clear(amountInput)
  await user.type(amountInput, '5')

  await user.click(screen.getByRole('button', { name: /save/i }))

  await waitFor(() => expect(putSpy).toHaveBeenCalled())
  const payloads = putSpy.mock.calls.map((call) => call[1])
  expect(payloads).toContainEqual({ key: 'QuotaGrantEnabled', value: 'true' })
  expect(
    payloads.some(
      (payload) =>
        (payload as { key: string }).key === 'QuotaGrantAmount' &&
        Number((payload as { value: string }).value) > 0
    )
  ).toBe(true)
})