import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../select'

describe('Select popup positioning', () => {
  it('opens below the trigger instead of covering it by default', async () => {
    render(
      <Select defaultValue='first'>
        <SelectTrigger aria-label='Options'>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value='first'>First</SelectItem>
          <SelectItem value='second'>Second</SelectItem>
        </SelectContent>
      </Select>
    )
    const user = userEvent.setup()

    await user.click(screen.getByRole('combobox', { name: 'Options' }))

    const listbox = await screen.findByRole('listbox')

    expect(listbox.closest('[data-slot="select-content"]')).toHaveAttribute(
      'data-align-trigger',
      'false'
    )
  })
})
