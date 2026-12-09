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
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'

export function ProjectGridSkeleton() {
  return (
    <div
      aria-busy='true'
      aria-label='Loading projects'
      className='grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3'
    >
      {Array.from({ length: 6 }, (_, index) => (
        <Card key={index} className='h-[350px] gap-0 py-0'>
          <Skeleton className='aspect-[2/1] w-full rounded-none' />
          <CardHeader className='gap-2 pt-4 pb-0'>
            <Skeleton className='h-5 w-20' />
            <Skeleton className='h-5 w-3/4' />
          </CardHeader>
          <CardContent className='flex flex-1 flex-col gap-3 pt-3'>
            <Skeleton className='h-4 w-full' />
            <Skeleton className='h-4 w-4/5' />
            <div className='mt-auto flex gap-2'>
              <Skeleton className='h-5 w-16' />
              <Skeleton className='h-5 w-14' />
              <Skeleton className='h-5 w-12' />
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
