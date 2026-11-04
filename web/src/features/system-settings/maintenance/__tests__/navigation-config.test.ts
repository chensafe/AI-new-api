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
import { describe, expect, it } from 'vitest'

import {
  HEADER_NAV_DEFAULT,
  SIDEBAR_MODULES_DEFAULT,
  parseHeaderNavModules,
  serializeHeaderNavModules,
} from '../config'

describe('project navigation settings', () => {
  it('keeps projects public by default for old configurations', () => {
    const parsed = parseHeaderNavModules('{"home":false}')

    expect(parsed.home).toBe(false)
    expect(parsed.projects).toEqual(HEADER_NAV_DEFAULT.projects)
  })

  it('round-trips project access settings', () => {
    const parsed = parseHeaderNavModules(
      JSON.stringify({
        projects: { enabled: true, requireAuth: true },
      })
    )
    const restored = parseHeaderNavModules(serializeHeaderNavModules(parsed))

    expect(restored.projects).toEqual({ enabled: true, requireAuth: true })
  })

  it('enables both project administration entries by default', () => {
    expect(SIDEBAR_MODULES_DEFAULT.admin.projects).toBe(true)
    expect(SIDEBAR_MODULES_DEFAULT.admin.project_categories).toBe(true)
  })
})
