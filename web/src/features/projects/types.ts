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
export type ProjectPublicationStatus = 'draft' | 'published' | 'unlisted'

export type ProjectDevelopmentStatus =
  | 'recruiting'
  | 'developing'
  | 'maintained'
  | 'archived'

export type ProjectSort = 'latest' | 'likes' | 'views'

export type ProjectOwner = {
  id: number
  display_name: string
}

export type ProjectCategory = {
  id: number
  name: string
  description: string
  sort_order: number
}

export type ProjectAdminCategory = ProjectCategory & {
  enabled: boolean
  created_at: number
  updated_at: number
}

export type ProjectListMember = {
  id: number
  name: string
  avatar_url?: string
  sort_order: number
}

export type ProjectMember = ProjectListMember & {
  role: string
  profile_url?: string
}

export type ProjectMemberStatus = 'pending' | 'accepted'

export type ProjectImage = {
  id: number
  url: string
  sort_order: number
}

export type ProjectList = {
  id: number
  title: string
  summary: string
  cover_image_url?: string
  tech_stack?: string
  tags?: string
  publication_status: ProjectPublicationStatus
  development_status: ProjectDevelopmentStatus
  like_count: number
  view_count: number
  created_at: number
  updated_at: number
  category?: ProjectCategory
  members?: ProjectListMember[]
}

export type ProjectDetail = ProjectList & {
  description: string
  contribution_guide?: string
  repository_url?: string
  demo_url?: string
  docs_url?: string
  contact_url?: string
  recruiting_roles?: string
  liked_by_me?: boolean
  owner?: ProjectOwner
  members?: ProjectMember[]
  images?: ProjectImage[]
}

export type OwnedProjectMember = ProjectMember & {
  user_id?: number
  student_id?: string
  status: ProjectMemberStatus
}

export type OwnedProject = Omit<ProjectDetail, 'liked_by_me' | 'members'> & {
  owner_id: number
  category_id: number
  members?: OwnedProjectMember[]
}

export type ProjectAdminList = {
  id: number
  title: string
  summary: string
  publication_status: ProjectPublicationStatus
  development_status: ProjectDevelopmentStatus
  like_count: number
  view_count: number
  updated_at: number
  owner?: ProjectOwner
  category?: ProjectCategory
}

export type ProjectAdminOverview = {
  total: number
  published: number
  draft: number
  unlisted: number
  recruiting: number
  likes: number
  views: number
}

export type ProjectAdminListQuery = {
  search?: string
  category_id?: number
  publication_status?: ProjectPublicationStatus
  development_status?: ProjectDevelopmentStatus
  p?: number
  page_size?: number
}

export type ProjectPage<T> = {
  items: T[]
  total: number
  page: number
  page_size: number
}

export type ProjectListQuery = {
  search?: string
  category_id?: number
  technology?: string
  tag?: string
  development_status?: ProjectDevelopmentStatus
  sort?: ProjectSort
  p?: number
  page_size?: number
}

export type ProjectMineQuery = {
  p?: number
  page_size?: number
}

export type ProjectMemberInput = {
  user_id?: number
  name: string
  student_id?: string
  role: string
  avatar_url?: string
  profile_url?: string
  sort_order?: number
}

export type ProjectImageInput = {
  url: string
  sort_order?: number
}

export type ProjectMutationRequest = {
  category_id: number
  title: string
  summary: string
  description: string
  contribution_guide: string
  cover_image_url?: string
  repository_url?: string
  demo_url?: string
  docs_url?: string
  contact_url?: string
  tech_stack: string[]
  tags: string[]
  recruiting_roles: string[]
  publication_status: ProjectPublicationStatus
  development_status: ProjectDevelopmentStatus
  members: ProjectMemberInput[]
  images: ProjectImageInput[]
}

export type ProjectUpdateRequest = Partial<ProjectMutationRequest>

export type ProjectCategoryMutationRequest = {
  name: string
  description?: string
  sort_order?: number
  enabled?: boolean
}

export type ProjectLikeResult = {
  liked: boolean
  like_count: number
}

export type ProjectImageUploadResult = {
  url: string
}

export type ProjectInvitation = {
  id: number
  project_id: number
  project_title: string
  project_summary: string
  owner_id: number
  owner_name: string
  role: string
  created_at: number
}
