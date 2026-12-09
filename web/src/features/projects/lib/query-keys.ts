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
import type { QueryClient } from '@tanstack/react-query'

import type {
  ProjectAdminListQuery,
  ProjectListQuery,
  ProjectMineQuery,
} from '../types'

export const projectKeys = {
  all: ['projects'] as const,
  list: (query: ProjectListQuery = {}) => ['projects', 'list', query] as const,
  detail: (projectId: number) => ['projects', 'detail', projectId] as const,
  mine: (query: ProjectMineQuery = {}) => ['projects', 'mine', query] as const,
  mineDetail: (projectId: number) =>
    ['projects', 'mine', 'detail', projectId] as const,
  invitationRoot: ['projects', 'invitations'] as const,
  invitations: (userId?: number) =>
    [...projectKeys.invitationRoot, userId ?? 0] as const,
  categories: ['project-categories'] as const,
  adminCategories: ['project-admin-categories'] as const,
  adminProjects: ['project-admin-projects'] as const,
  adminProjectList: (query: ProjectAdminListQuery = {}) =>
    ['project-admin-projects', 'list', query] as const,
  adminOverview: ['project-admin-projects', 'overview'] as const,
}

export function invalidateProjectQueries(
  client: QueryClient,
  projectId?: number
) {
  const tasks = [
    client.invalidateQueries({ queryKey: projectKeys.all }),
    client.invalidateQueries({ queryKey: projectKeys.categories }),
    client.invalidateQueries({ queryKey: projectKeys.adminCategories }),
    client.invalidateQueries({ queryKey: projectKeys.adminProjects }),
  ]
  if (projectId) {
    tasks.push(
      client.invalidateQueries({ queryKey: projectKeys.detail(projectId) })
    )
  }
  return Promise.all(tasks)
}

export function invalidateProjectCategoryQueries(client: QueryClient) {
  return Promise.all([
    client.invalidateQueries({ queryKey: projectKeys.categories }),
    client.invalidateQueries({ queryKey: projectKeys.adminCategories }),
    client.invalidateQueries({ queryKey: projectKeys.all }),
  ])
}
