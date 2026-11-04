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
import * as z from 'zod'

import { PROJECTS_MAX_IMAGES, PROJECTS_MAX_MEMBERS } from '../constants'
import type { ProjectMutationRequest } from '../types'

function isHttpUrl(value: string): boolean {
  try {
    const parsed = new URL(value)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

function isAssetUrl(value: string): boolean {
  if (!value || /\s/.test(value)) return false
  if (value.startsWith('/')) return !value.startsWith('//')
  return isHttpUrl(value)
}

const optionalHttpUrl = z
  .string()
  .trim()
  .max(1024)
  .refine((value) => value === '' || isHttpUrl(value), {
    message: 'Enter a valid HTTP or HTTPS URL',
  })
  .optional()

const optionalAssetUrl = z
  .string()
  .trim()
  .max(1024)
  .refine((value) => value === '' || isAssetUrl(value), {
    message: 'Enter a valid image URL',
  })
  .optional()

const projectMemberSchema = z.object({
  user_id: z.number().int().nonnegative().optional(),
  name: z.string().trim().min(1, 'Name is required').max(80),
  student_id: z.string().trim().max(64).optional(),
  role: z.string().trim().min(1, 'Role is required').max(80),
  avatar_url: optionalAssetUrl,
  profile_url: optionalHttpUrl,
  sort_order: z.number().int().nonnegative().optional(),
})

const projectImageSchema = z.object({
  url: z
    .string()
    .trim()
    .min(1, 'Image URL is required')
    .max(1024)
    .refine(isAssetUrl, { message: 'Enter a valid image URL' }),
  sort_order: z.number().int().nonnegative().optional(),
})

export const projectFormSchema = z.object({
  category_id: z.number().int().positive('Select a category'),
  title: z.string().trim().min(1, 'Title is required').max(160),
  summary: z.string().trim().min(1, 'Summary is required').max(500),
  description: z
    .string()
    .trim()
    .max(32 * 1024),
  contribution_guide: z
    .string()
    .trim()
    .max(32 * 1024),
  cover_image_url: optionalAssetUrl,
  repository_url: optionalHttpUrl,
  demo_url: optionalHttpUrl,
  docs_url: optionalHttpUrl,
  contact_url: optionalHttpUrl,
  tech_stack: z.array(z.string().trim().min(1).max(80)).max(40),
  tags: z.array(z.string().trim().min(1).max(80)).max(40),
  recruiting_roles: z.array(z.string().trim().min(1).max(80)).max(20),
  publication_status: z.enum(['draft', 'published', 'unlisted']),
  development_status: z.enum([
    'recruiting',
    'developing',
    'maintained',
    'archived',
  ]),
  members: z.array(projectMemberSchema).max(PROJECTS_MAX_MEMBERS),
  images: z.array(projectImageSchema).max(PROJECTS_MAX_IMAGES),
})

export type ProjectFormValues = z.infer<typeof projectFormSchema>

export function splitProjectList(value?: string): string[] {
  if (!value) return []
  return value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
}

export function projectMutationFromForm(
  values: ProjectFormValues
): ProjectMutationRequest {
  return {
    category_id: values.category_id,
    title: values.title,
    summary: values.summary,
    description: values.description,
    contribution_guide: values.contribution_guide,
    cover_image_url: values.cover_image_url?.trim() || undefined,
    repository_url: values.repository_url?.trim() || undefined,
    demo_url: values.demo_url?.trim() || undefined,
    docs_url: values.docs_url?.trim() || undefined,
    contact_url: values.contact_url?.trim() || undefined,
    tech_stack: values.tech_stack,
    tags: values.tags,
    recruiting_roles: values.recruiting_roles,
    publication_status: values.publication_status,
    development_status: values.development_status,
    members: values.members,
    images: values.images,
  }
}
