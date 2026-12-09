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
import type {
  ProjectDevelopmentStatus,
  ProjectPublicationStatus,
  ProjectSort,
} from './types'

export const PROJECTS_DEFAULT_PAGE_SIZE = 12
export const PROJECTS_MAX_MEMBERS = 20
export const PROJECTS_MAX_IMAGES = 8

export const PROJECT_PUBLICATION_STATUS_OPTIONS: Array<{
  value: ProjectPublicationStatus
  labelKey: string
}> = [
  { value: 'draft', labelKey: 'Draft' },
  { value: 'published', labelKey: 'Published' },
  { value: 'unlisted', labelKey: 'Unlisted' },
]

export const PROJECT_DEVELOPMENT_STATUS_OPTIONS: Array<{
  value: ProjectDevelopmentStatus
  labelKey: string
}> = [
  { value: 'recruiting', labelKey: 'Recruiting' },
  { value: 'developing', labelKey: 'Developing' },
  { value: 'maintained', labelKey: 'Maintained' },
  { value: 'archived', labelKey: 'Archived' },
]

export const PROJECT_SORT_OPTIONS: Array<{
  value: ProjectSort
  labelKey: string
}> = [
  { value: 'latest', labelKey: 'Latest' },
  { value: 'likes', labelKey: 'Most liked' },
  { value: 'views', labelKey: 'Most viewed' },
]

export const PROJECT_PUBLICATION_STATUS_LABEL_KEYS: Record<
  ProjectPublicationStatus,
  string
> = {
  draft: 'Draft',
  published: 'Published',
  unlisted: 'Unlisted',
}

export const PROJECT_DEVELOPMENT_STATUS_LABEL_KEYS: Record<
  ProjectDevelopmentStatus,
  string
> = {
  recruiting: 'Recruiting',
  developing: 'Developing',
  maintained: 'Maintained',
  archived: 'Archived',
}
