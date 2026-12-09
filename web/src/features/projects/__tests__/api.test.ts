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
import { QueryClient } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import {
  createProject,
  getProject,
  getProjects,
  likeProject,
  unlikeProject,
  uploadProjectImage,
} from '../api'
import { invalidateProjectQueries, projectKeys } from '../lib/query-keys'
import type { ProjectList, ProjectPage } from '../types'

const projectPage: ProjectPage<ProjectList> = {
  items: [],
  total: 0,
  page: 2,
  page_size: 12,
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('project API', () => {
  it('serializes project list filters and page parameters', async () => {
    const get = vi.spyOn(api, 'get').mockResolvedValue({
      data: { success: true, data: projectPage },
    })

    await expect(
      getProjects({
        search: '  agent  ',
        category_id: 3,
        technology: 'Go',
        tag: 'tools',
        development_status: 'recruiting',
        sort: 'likes',
        p: 2,
        page_size: 12,
      })
    ).resolves.toEqual(projectPage)
    expect(get).toHaveBeenCalledWith('/api/projects', {
      params: {
        search: 'agent',
        category_id: 3,
        technology: 'Go',
        tag: 'tools',
        development_status: 'recruiting',
        sort: 'likes',
        p: 2,
        page_size: 12,
      },
    })
  })

  it('propagates failed project responses', async () => {
    vi.spyOn(api, 'get').mockResolvedValue({
      data: { success: false, message: 'Project not found' },
    })

    await expect(getProject(9)).rejects.toThrow('Project not found')
  })

  it('sends project create, like and unlike requests to their endpoints', async () => {
    const post = vi
      .spyOn(api, 'post')
      .mockResolvedValueOnce({ data: { success: true, data: { id: 11 } } })
      .mockResolvedValueOnce({
        data: {
          success: true,
          data: { liked: true, like_count: 4 },
        },
      })
    const remove = vi.spyOn(api, 'delete').mockResolvedValueOnce({
      data: {
        success: true,
        data: { liked: false, like_count: 3 },
      },
    })

    const request = {
      category_id: 1,
      title: 'Project',
      summary: 'Summary',
      description: 'Description',
      contribution_guide: 'Contribution guide',
      tech_stack: ['Go'],
      tags: ['tools'],
      recruiting_roles: [],
      publication_status: 'draft' as const,
      development_status: 'developing' as const,
      members: [],
      images: [],
    }

    await createProject(request)
    await likeProject(11)
    await unlikeProject(11)

    expect(post).toHaveBeenNthCalledWith(1, '/api/projects', request)
    expect(post).toHaveBeenNthCalledWith(2, '/api/projects/11/like')
    expect(remove).toHaveBeenCalledWith('/api/projects/11/like')
  })

  it('uploads the selected file through the file multipart field', async () => {
    const post = vi.spyOn(api, 'post').mockResolvedValue({
      data: {
        success: true,
        data: { url: '/api/project-images/cover.png' },
      },
    })
    const file = new File(['image'], 'cover.png', { type: 'image/png' })

    await expect(uploadProjectImage(file)).resolves.toEqual({
      url: '/api/project-images/cover.png',
    })

    expect(post).toHaveBeenCalledOnce()
    expect(post.mock.calls[0][0]).toBe('/api/projects/images')
    const form = post.mock.calls[0][1] as FormData
    const uploaded = form.get('file') as File
    expect(uploaded.name).toBe('cover.png')
    expect(uploaded.type).toBe('image/png')
  })
})

describe('project query keys and invalidation', () => {
  it('builds stable list, detail and mine keys', () => {
    expect(projectKeys.list({ search: 'agent' })).toEqual([
      'projects',
      'list',
      { search: 'agent' },
    ])
    expect(projectKeys.detail(7)).toEqual(['projects', 'detail', 7])
    expect(projectKeys.mineDetail(7)).toEqual(['projects', 'mine', 'detail', 7])
    expect(projectKeys.mine({ p: 2 })).toEqual(['projects', 'mine', { p: 2 }])
  })

  it('invalidates list, detail, mine, and category queries after mutations', async () => {
    const client = new QueryClient()
    const invalidate = vi
      .spyOn(client, 'invalidateQueries')
      .mockResolvedValue(undefined)

    await invalidateProjectQueries(client, 7)

    expect(invalidate).toHaveBeenCalledWith({ queryKey: projectKeys.all })
    expect(invalidate).toHaveBeenCalledWith({
      queryKey: projectKeys.detail(7),
    })
    expect(invalidate).toHaveBeenCalledWith({
      queryKey: projectKeys.categories,
    })
  })
})
