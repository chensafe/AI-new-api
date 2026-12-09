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
import {
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { render, screen, within } from '@testing-library/react'
import { expect, it } from 'vitest'

import { usageLogSchema } from '../../data/schema'
import { useCommonLogsColumns } from '../columns/common-logs-columns'
import { UsageLogsProvider } from '../usage-logs-provider'

const log = usageLogSchema.parse({
  id: 1,
  user_id: 2,
  created_at: 1793678177,
  type: 1,
  content: '',
  username: '2401170103',
  display_name: '张三',
  model_name: '',
  quota: 0,
})

function UserCellFixture() {
  const columns = useCommonLogsColumns(true, false)
  const table = useReactTable({
    data: [log],
    columns,
    getCoreRowModel: getCoreRowModel(),
  })
  const userCell = table
    .getRowModel()
    .rows[0].getVisibleCells()
    .find((cell) => cell.column.id === 'user')

  if (!userCell) return null
  return flexRender(userCell.column.columnDef.cell, userCell.getContext())
}

it('shows the display name above the student ID in the user cell', () => {
  render(
    <UsageLogsProvider>
      <UserCellFixture />
    </UsageLogsProvider>
  )

  const userButton = screen.getByRole('button')
  expect(within(userButton).getByText('张三')).toBeVisible()
  expect(within(userButton).getByText('2401170103')).toBeVisible()
})
