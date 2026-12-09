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
import { keepPreviousData, useQuery } from '@tanstack/react-query'

import {
  getProjectAdminCategories,
  getProjectAdminOverview,
  getProjectAdminProjects,
  getProjectCategories,
  getProjects,
} from '../api'
import { projectKeys } from '../lib/query-keys'
import type { ProjectAdminListQuery, ProjectListQuery } from '../types'

export function useProjectsQuery(query: ProjectListQuery = {}) {
  return useQuery({
    queryKey: projectKeys.list(query),
    queryFn: () => getProjects(query),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

export function useProjectCategoriesQuery(enabled = true) {
  return useQuery({
    queryKey: projectKeys.categories,
    queryFn: getProjectCategories,
    enabled,
    staleTime: 5 * 60 * 1000,
  })
}

export function useProjectAdminProjectsQuery(
  query: ProjectAdminListQuery = {},
  enabled = true
) {
  return useQuery({
    queryKey: projectKeys.adminProjectList(query),
    queryFn: () => getProjectAdminProjects(query),
    enabled,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

export function useProjectAdminOverviewQuery(enabled = true) {
  return useQuery({
    queryKey: projectKeys.adminOverview,
    queryFn: getProjectAdminOverview,
    enabled,
    staleTime: 30_000,
  })
}

export function useProjectAdminCategoriesQuery(enabled = true) {
  return useQuery({
    queryKey: projectKeys.adminCategories,
    queryFn: getProjectAdminCategories,
    enabled,
    staleTime: 60_000,
  })
}
