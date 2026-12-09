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
import { zodResolver } from '@hookform/resolvers/zod'
import { act, render, screen } from '@testing-library/react'
import { useForm } from 'react-hook-form'
import { afterEach, describe, expect, it } from 'vitest'

import { Form } from '@/components/ui/form'
import i18n from '@/i18n/config'
import en from '@/i18n/locales/en.json'

import { ProjectMemberEditor } from '../components/project-member-editor'
import {
  projectFormSchema,
  type ProjectFormValues,
} from '../lib/project-schema'

const defaultValues: ProjectFormValues = {
  category_id: 1,
  title: 'Project',
  summary: 'Summary',
  description: '',
  contribution_guide: '',
  cover_image_url: '',
  repository_url: '',
  demo_url: '',
  docs_url: '',
  contact_url: '',
  tech_stack: [],
  tags: [],
  recruiting_roles: [],
  publication_status: 'draft',
  development_status: 'developing',
  members: [
    {
      user_id: 2,
      status: 'pending',
      name: 'Pending Member',
      student_id: '24010002',
      role: 'Maintainer',
      avatar_url: '',
      profile_url: '',
      sort_order: 1,
    },
  ],
  images: [],
}

function MemberEditorHarness() {
  const form = useForm<ProjectFormValues>({
    resolver: zodResolver(projectFormSchema),
    defaultValues,
  })
  return (
    <Form {...form}>
      <ProjectMemberEditor form={form} currentUser={null} />
    </Form>
  )
}

afterEach(async () => {
  await i18n.changeLanguage('en')
})

describe('project member editor', () => {
  it('shows a matched site user as awaiting confirmation', async () => {
    i18n.addResourceBundle('en', 'translation', en.translation, true, true)
    await act(() => i18n.changeLanguage('en'))

    render(<MemberEditorHarness />)

    expect(await screen.findByText('Awaiting confirmation')).toBeVisible()
    expect(screen.getByDisplayValue('Pending Member')).toBeDisabled()
    expect(screen.getByDisplayValue('24010002')).toBeDisabled()
  })
})
