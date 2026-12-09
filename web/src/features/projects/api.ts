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
import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type {
  OwnedProject,
  ProjectAdminCategory,
  ProjectAdminList,
  ProjectAdminListQuery,
  ProjectAdminOverview,
  ProjectCategory,
  ProjectCategoryMutationRequest,
  ProjectDetail,
  ProjectImageUploadResult,
  ProjectInvitation,
  ProjectLikeResult,
  ProjectList,
  ProjectListQuery,
  ProjectMineQuery,
  ProjectMutationRequest,
  ProjectPage,
  ProjectUpdateRequest,
} from './types'

type ApiResponse<T> = {
  success: boolean
  message?: string
  message_key?: string
  message_params?: Record<string, unknown>
  data?: T
}

function projectQueryParams(query: ProjectListQuery) {
  const params: Record<string, string | number> = {}
  const search = query.search?.trim()
  const technology = query.technology?.trim()
  const tag = query.tag?.trim()
  if (search) params.search = search
  if (query.category_id && query.category_id > 0) {
    params.category_id = query.category_id
  }
  if (technology) params.technology = technology
  if (tag) params.tag = tag
  if (query.development_status) {
    params.development_status = query.development_status
  }
  if (query.sort) params.sort = query.sort
  if (query.p) params.p = query.p
  if (query.page_size) params.page_size = query.page_size
  return params
}

function pageQueryParams(query: ProjectMineQuery) {
  const params: Record<string, number> = {}
  if (query.p) params.p = query.p
  if (query.page_size) params.page_size = query.page_size
  return params
}

export async function getProjects(
  query: ProjectListQuery = {}
): Promise<ProjectPage<ProjectList>> {
  const response = await api.get<ApiResponse<ProjectPage<ProjectList>>>(
    '/api/projects',
    { params: projectQueryParams(query) }
  )
  return requireServerSuccess(response.data).data as ProjectPage<ProjectList>
}

export async function getProject(projectId: number): Promise<ProjectDetail> {
  const response = await api.get<ApiResponse<ProjectDetail>>(
    `/api/projects/${projectId}`
  )
  return requireServerSuccess(response.data).data as ProjectDetail
}

export async function getProjectCategories(): Promise<ProjectCategory[]> {
  const response = await api.get<ApiResponse<ProjectCategory[]>>(
    '/api/project-categories'
  )
  return requireServerSuccess(response.data).data ?? []
}

export async function getMyProject(projectId: number): Promise<OwnedProject> {
  const response = await api.get<ApiResponse<OwnedProject>>(
    `/api/projects/mine/${projectId}`
  )
  return requireServerSuccess(response.data).data as OwnedProject
}

export async function getMyProjects(
  query: ProjectMineQuery = {}
): Promise<ProjectPage<OwnedProject>> {
  const response = await api.get<ApiResponse<ProjectPage<OwnedProject>>>(
    '/api/projects/mine',
    { params: pageQueryParams(query) }
  )
  return requireServerSuccess(response.data).data as ProjectPage<OwnedProject>
}

export async function getProjectInvitations(): Promise<ProjectInvitation[]> {
  const response = await api.get<ApiResponse<ProjectInvitation[]>>(
    '/api/projects/invitations'
  )
  return requireServerSuccess(response.data).data ?? []
}

export async function acceptProjectInvitation(
  invitationId: number
): Promise<void> {
  const response = await api.post<ApiResponse<null>>(
    `/api/projects/invitations/${invitationId}/accept`
  )
  requireServerSuccess(response.data)
}

export async function declineProjectInvitation(
  invitationId: number
): Promise<void> {
  const response = await api.delete<ApiResponse<null>>(
    `/api/projects/invitations/${invitationId}`
  )
  requireServerSuccess(response.data)
}

export async function createProject(
  request: ProjectMutationRequest
): Promise<OwnedProject> {
  const response = await api.post<ApiResponse<OwnedProject>>(
    '/api/projects',
    request
  )
  return requireServerSuccess(response.data).data as OwnedProject
}

export async function updateProject(
  projectId: number,
  request: ProjectUpdateRequest
): Promise<OwnedProject> {
  const response = await api.patch<ApiResponse<OwnedProject>>(
    `/api/projects/${projectId}`,
    request
  )
  return requireServerSuccess(response.data).data as OwnedProject
}

export async function deleteProject(projectId: number): Promise<void> {
  const response = await api.delete<ApiResponse<null>>(
    `/api/projects/${projectId}`
  )
  requireServerSuccess(response.data)
}

export async function likeProject(
  projectId: number
): Promise<ProjectLikeResult> {
  const response = await api.post<ApiResponse<ProjectLikeResult>>(
    `/api/projects/${projectId}/like`
  )
  return requireServerSuccess(response.data).data as ProjectLikeResult
}

export async function unlikeProject(
  projectId: number
): Promise<ProjectLikeResult> {
  const response = await api.delete<ApiResponse<ProjectLikeResult>>(
    `/api/projects/${projectId}/like`
  )
  return requireServerSuccess(response.data).data as ProjectLikeResult
}

export async function uploadProjectImage(
  file: File
): Promise<ProjectImageUploadResult> {
  const form = new FormData()
  form.append('file', file, file.name)
  const response = await api.post<ApiResponse<ProjectImageUploadResult>>(
    '/api/projects/images',
    form
  )
  return requireServerSuccess(response.data).data as ProjectImageUploadResult
}

export async function getProjectAdminProjects(
  query: ProjectAdminListQuery = {}
): Promise<ProjectPage<ProjectAdminList>> {
  const params: Record<string, string | number> = {}
  if (query.search?.trim()) params.search = query.search.trim()
  if (query.category_id && query.category_id > 0) {
    params.category_id = query.category_id
  }
  if (query.publication_status) {
    params.publication_status = query.publication_status
  }
  if (query.development_status) {
    params.development_status = query.development_status
  }
  if (query.p) params.p = query.p
  if (query.page_size) params.page_size = query.page_size
  const response = await api.get<ApiResponse<ProjectPage<ProjectAdminList>>>(
    '/api/project/admin/projects',
    { params }
  )
  return requireServerSuccess(response.data)
    .data as ProjectPage<ProjectAdminList>
}

export async function getProjectAdminOverview(): Promise<ProjectAdminOverview> {
  const response = await api.get<ApiResponse<ProjectAdminOverview>>(
    '/api/project/admin/overview'
  )
  return requireServerSuccess(response.data).data as ProjectAdminOverview
}

export async function getProjectAdminCategories(): Promise<
  ProjectAdminCategory[]
> {
  const response = await api.get<ApiResponse<ProjectAdminCategory[]>>(
    '/api/project/admin/categories'
  )
  return requireServerSuccess(response.data).data ?? []
}

export async function createProjectAdminCategory(
  request: ProjectCategoryMutationRequest
): Promise<ProjectAdminCategory> {
  const response = await api.post<ApiResponse<ProjectAdminCategory>>(
    '/api/project/admin/categories',
    request
  )
  return requireServerSuccess(response.data).data as ProjectAdminCategory
}

export async function updateProjectAdminCategory(
  categoryId: number,
  request: ProjectCategoryMutationRequest
): Promise<ProjectAdminCategory> {
  const response = await api.put<ApiResponse<ProjectAdminCategory>>(
    `/api/project/admin/categories/${categoryId}`,
    request
  )
  return requireServerSuccess(response.data).data as ProjectAdminCategory
}

export async function deleteProjectAdminCategory(
  categoryId: number
): Promise<void> {
  const response = await api.delete<ApiResponse<null>>(
    `/api/project/admin/categories/${categoryId}`
  )
  requireServerSuccess(response.data)
}
