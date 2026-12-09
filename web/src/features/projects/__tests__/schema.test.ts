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

import { projectFormSchema } from '../lib/project-schema'

const validProject = {
  category_id: 1,
  title: 'Project',
  summary: 'Summary',
  description: 'Description',
  contribution_guide: 'Contribution guide',
  cover_image_url: '/api/project-images/cover.png',
  repository_url: 'https://example.com/repository',
  demo_url: '',
  docs_url: '',
  contact_url: '',
  tech_stack: ['Go'],
  tags: ['tools'],
  recruiting_roles: [],
  publication_status: 'draft' as const,
  development_status: 'developing' as const,
  members: [],
  images: [],
}

describe('project form schema', () => {
  it('accepts HTTP links and internal uploaded image paths', () => {
    const result = projectFormSchema.safeParse(validProject)

    expect(result.success).toBe(true)
  })

  it('rejects unsafe external links and protocol-relative image paths', () => {
    expect(
      projectFormSchema.safeParse({
        ...validProject,
        repository_url: 'javascript:alert(1)',
      }).success
    ).toBe(false)
    expect(
      projectFormSchema.safeParse({
        ...validProject,
        cover_image_url: '//example.com/cover.png',
      }).success
    ).toBe(false)
  })

  it('enforces the screenshot limit', () => {
    const images = Array.from({ length: 9 }, (_, index) => ({
      url: `/api/project-images/${String(index).padStart(32, '0')}.png`,
    }))

    expect(
      projectFormSchema.safeParse({ ...validProject, images }).success
    ).toBe(false)
  })
})
