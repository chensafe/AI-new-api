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
import { useNavigate, useSearch } from '@tanstack/react-router'
import { useEffect, useMemo, useState } from 'react'
import * as z from 'zod'

import { PROJECTS_DEFAULT_PAGE_SIZE } from '../constants'
import type { ProjectListQuery } from '../types'

export const projectSearchSchema = z.object({
  search: z.string().trim().optional().catch(undefined),
  category: z.coerce.number().int().positive().optional().catch(undefined),
  sort: z.enum(['latest', 'likes', 'views']).optional().catch(undefined),
  development: z
    .enum(['recruiting', 'developing', 'maintained', 'archived'])
    .optional()
    .catch(undefined),
  technology: z.string().trim().optional().catch(undefined),
  tag: z.string().trim().optional().catch(undefined),
  page: z.coerce.number().int().positive().optional().catch(undefined),
})

export type ProjectSearch = z.infer<typeof projectSearchSchema>

export function useProjectFilters() {
  const search = useSearch({ from: '/projects/' })
  const navigate = useNavigate({ from: '/projects/' })
  const [searchInput, setSearchInput] = useState(search.search ?? '')

  useEffect(() => {
    setSearchInput(search.search ?? '')
  }, [search.search])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const nextSearch = searchInput.trim()
      if (nextSearch === (search.search ?? '')) return
      navigate({
        to: '/projects',
        search: (previous) => ({
          ...previous,
          search: nextSearch || undefined,
          page: undefined,
        }),
        replace: true,
      })
    }, 300)
    return () => window.clearTimeout(timer)
  }, [navigate, search.search, searchInput])

  const query = useMemo<ProjectListQuery>(
    () => ({
      search: search.search,
      category_id: search.category,
      sort: search.sort ?? 'latest',
      development_status: search.development,
      technology: search.technology,
      tag: search.tag,
      p: search.page ?? 1,
      page_size: PROJECTS_DEFAULT_PAGE_SIZE,
    }),
    [search]
  )

  const update = (patch: Partial<ProjectSearch>) => {
    navigate({
      to: '/projects',
      search: (previous) => ({
        ...previous,
        ...patch,
        page: undefined,
      }),
    })
  }

  const clearFilters = () => {
    setSearchInput('')
    navigate({ to: '/projects', search: {} })
  }

  const advancedFilterCount = [
    search.development,
    search.technology,
    search.tag,
  ].filter(Boolean).length

  return {
    search,
    searchInput,
    setSearchInput,
    query,
    setCategory: (category?: number) => update({ category }),
    setSort: (sort: ProjectSearch['sort']) => update({ sort }),
    setPage: (page: number) => {
      navigate({
        to: '/projects',
        search: (previous) => ({ ...previous, page }),
      })
    },
    applyFilters: (values: {
      development?: ProjectSearch['development']
      technology?: string
      tag?: string
    }) => update(values),
    clearFilters,
    activeFilterCount: advancedFilterCount,
    hasActiveFilters: Boolean(
      search.category ||
      search.sort ||
      search.development ||
      search.technology ||
      search.tag
    ),
  }
}
