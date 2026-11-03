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
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { UserQuotaGrantDialog } from '../user-quota-grant-dialog'

beforeEach(() => {
  vi.spyOn(api, 'post').mockResolvedValue({ data: { success: true } })
})

test('saves force-off override for the selected user', async () => {
  const user = userEvent.setup()
  const onOpenChange = vi.fn()
  const onSuccess = vi.fn()

  render(
    <UserQuotaGrantDialog
      open
      onOpenChange={onOpenChange}
      user={{ id: 2, username: '2401170103', quota_grant_mode: 0 }}
      onSuccess={onSuccess}
    />
  )

  await user.click(screen.getByText('Always disabled'))
  await user.click(screen.getByRole('button', { name: 'Save' }))

  await waitFor(() =>
    expect(api.post).toHaveBeenCalledWith('/api/user/manage', {
      id: 2,
      action: 'quota_grant_mode',
      value: 2,
    })
  )
  expect(onOpenChange).toHaveBeenCalledWith(false)
  expect(onSuccess).toHaveBeenCalled()
})

test('reflects the stored force-on override when opened', async () => {
  const user = userEvent.setup()

  render(
    <UserQuotaGrantDialog
      open
      onOpenChange={vi.fn()}
      user={{ id: 7, username: 'student', quota_grant_mode: 1 }}
    />
  )

  const radios = screen.getAllByRole('radio')
  expect(radios[1]).toHaveAttribute('aria-checked', 'true')

  await user.click(screen.getByRole('button', { name: 'Save' }))
  await waitFor(() =>
    expect(api.post).toHaveBeenCalledWith('/api/user/manage', {
      id: 7,
      action: 'quota_grant_mode',
      value: 1,
    })
  )
})
