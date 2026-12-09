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
import {
  Avatar,
  AvatarFallback,
  AvatarGroup,
  AvatarGroupCount,
  AvatarImage,
} from '@/components/ui/avatar'

import type { ProjectListMember } from '../types'

export function ProjectMemberAvatars(props: { members?: ProjectListMember[] }) {
  if (!props.members?.length) return null
  const visible = props.members.slice(0, 3)
  const remaining = props.members.length - visible.length

  return (
    <AvatarGroup role='group' aria-label={`${props.members.length} members`}>
      {visible.map((member) => (
        <Avatar key={member.id} size='sm' title={member.name}>
          {member.avatar_url && (
            <AvatarImage src={member.avatar_url} alt={member.name} />
          )}
          <AvatarFallback>
            {member.name.slice(0, 1).toUpperCase()}
          </AvatarFallback>
        </Avatar>
      ))}
      {remaining > 0 && (
        <AvatarGroupCount className='size-6 text-xs'>
          +{remaining}
        </AvatarGroupCount>
      )}
    </AvatarGroup>
  )
}
