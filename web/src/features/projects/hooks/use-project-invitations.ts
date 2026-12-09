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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  acceptProjectInvitation,
  declineProjectInvitation,
  getProjectInvitations,
} from '../api'
import { invalidateProjectQueries, projectKeys } from '../lib/query-keys'

export function useProjectInvitationsQuery(userId?: number, enabled = true) {
  return useQuery({
    queryKey: projectKeys.invitations(userId),
    queryFn: getProjectInvitations,
    enabled: enabled && Boolean(userId),
    staleTime: 15_000,
  })
}

export function useProjectInvitationMutations() {
  const client = useQueryClient()
  const invalidate = () =>
    Promise.all([
      client.invalidateQueries({ queryKey: projectKeys.invitationRoot }),
      invalidateProjectQueries(client),
    ])

  const accept = useMutation({
    mutationFn: acceptProjectInvitation,
    onSuccess: invalidate,
  })
  const decline = useMutation({
    mutationFn: declineProjectInvitation,
    onSuccess: invalidate,
  })

  return { accept, decline }
}
