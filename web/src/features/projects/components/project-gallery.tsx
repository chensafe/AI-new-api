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
import { useTranslation } from 'react-i18next'

import type { ProjectImage } from '../types'

export function ProjectGallery(props: { images?: ProjectImage[] }) {
  const { t } = useTranslation()
  if (!props.images?.length) return null

  return (
    <section aria-labelledby='project-gallery-title' className='space-y-3'>
      <h2 id='project-gallery-title' className='text-lg font-semibold'>
        {t('Project screenshots')}
      </h2>
      <div className='grid gap-3 sm:grid-cols-2'>
        {props.images.map((image) => (
          <a
            key={image.id}
            href={image.url}
            target='_blank'
            rel='noopener noreferrer'
            className='bg-muted focus-visible:ring-ring/50 overflow-hidden rounded-lg border focus-visible:ring-3 focus-visible:outline-none'
            aria-label={t('Open project screenshot')}
          >
            <img
              src={image.url}
              alt=''
              loading='lazy'
              className='aspect-video w-full object-cover transition-transform duration-200 hover:scale-[1.015]'
            />
          </a>
        ))}
      </div>
    </section>
  )
}
