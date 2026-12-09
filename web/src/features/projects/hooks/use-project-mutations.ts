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
import { useMutation, useQueryClient } from '@tanstack/react-query'

import {
  createProject,
  createProjectAdminCategory,
  deleteProject,
  deleteProjectAdminCategory,
  likeProject,
  unlikeProject,
  updateProject,
  updateProjectAdminCategory,
  uploadProjectImage,
} from '../api'
import {
  invalidateProjectCategoryQueries,
  invalidateProjectQueries,
} from '../lib/query-keys'
import type {
  ProjectCategoryMutationRequest,
  ProjectMutationRequest,
  ProjectUpdateRequest,
} from '../types'

export function useCreateProjectMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (request: ProjectMutationRequest) => createProject(request),
    onSuccess: (project) => invalidateProjectQueries(client, project.id),
  })
}

export function useUpdateProjectMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: { projectId: number; request: ProjectUpdateRequest }) =>
      updateProject(input.projectId, input.request),
    onSuccess: (project) => invalidateProjectQueries(client, project.id),
  })
}

export function useDeleteProjectMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (projectId: number) => deleteProject(projectId),
    onSuccess: (_data, projectId) =>
      invalidateProjectQueries(client, projectId),
  })
}

export function useLikeProjectMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (projectId: number) => likeProject(projectId),
    onSuccess: (_data, projectId) =>
      invalidateProjectQueries(client, projectId),
  })
}

export function useUnlikeProjectMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (projectId: number) => unlikeProject(projectId),
    onSuccess: (_data, projectId) =>
      invalidateProjectQueries(client, projectId),
  })
}

export function useUploadProjectImageMutation() {
  return useMutation({
    mutationFn: (file: File) => uploadProjectImage(file),
  })
}

export function useCreateProjectCategoryMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (request: ProjectCategoryMutationRequest) =>
      createProjectAdminCategory(request),
    onSuccess: () => invalidateProjectCategoryQueries(client),
  })
}

export function useUpdateProjectCategoryMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: {
      categoryId: number
      request: ProjectCategoryMutationRequest
    }) => updateProjectAdminCategory(input.categoryId, input.request),
    onSuccess: () => invalidateProjectCategoryQueries(client),
  })
}

export function useDeleteProjectCategoryMutation() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: (categoryId: number) => deleteProjectAdminCategory(categoryId),
    onSuccess: () => invalidateProjectCategoryQueries(client),
  })
}
