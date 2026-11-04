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
*/ import {
  ArrowDown,
  ArrowUp,
  ImagePlus,
  Loader2,
  Trash2,
  Upload,
} from 'lucide-react'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

import { PROJECTS_MAX_IMAGES } from '../constants'
import { useUploadProjectImageMutation } from '../hooks/use-project-mutations'
import type { ProjectImageInput } from '../types'

const allowedImageTypes = new Set(['image/jpeg', 'image/png', 'image/webp'])
const maxImageBytes = 5 * 1024 * 1024

function useProjectImageUpload() {
  const { t } = useTranslation()
  const mutation = useUploadProjectImageMutation()
  const [error, setError] = useState<string | null>(null)

  const upload = async (file: File) => {
    setError(null)
    if (!allowedImageTypes.has(file.type)) {
      const message = t('Choose a JPEG, PNG, or WebP image.')
      setError(message)
      throw new Error(message)
    }
    if (file.size > maxImageBytes) {
      const message = t('The image must be 5 MiB or smaller.')
      setError(message)
      throw new Error(message)
    }
    try {
      return await mutation.mutateAsync(file)
    } catch (uploadError) {
      const message =
        uploadError instanceof Error
          ? uploadError.message
          : t('Image upload failed')
      setError(message)
      throw uploadError
    }
  }

  return {
    upload,
    uploading: mutation.isPending,
    error,
    clearError: () => setError(null),
  }
}
type ProjectCoverUploaderProps = {
  value?: string
  onChange: (value?: string) => void
}

export function ProjectCoverUploader(props: ProjectCoverUploaderProps) {
  const { t } = useTranslation()
  const inputRef = useRef<HTMLInputElement>(null)
  const uploader = useProjectImageUpload()

  const selectFile = async (file?: File) => {
    if (!file) return
    uploader.clearError()
    try {
      const result = await uploader.upload(file)
      props.onChange(result.url)
    } catch {
      // The uploader keeps the user-facing error visible.
    }
  }

  return (
    <div className='space-y-3'>
      {props.value ? (
        <div className='bg-muted relative overflow-hidden rounded-xl border'>
          <img
            src={props.value}
            alt={t('Project cover preview')}
            className='aspect-[2/1] w-full object-cover'
          />
          <Button
            type='button'
            variant='destructive'
            size='icon-sm'
            className='absolute top-2 right-2'
            onClick={() => props.onChange(undefined)}
            aria-label={t('Remove cover image')}
          >
            <Trash2 aria-hidden='true' />
          </Button>
        </div>
      ) : (
        <button
          type='button'
          onClick={() => inputRef.current?.click()}
          className='bg-muted/50 hover:bg-muted focus-visible:ring-ring/50 flex min-h-36 w-full flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-6 text-center transition-colors focus-visible:ring-3 focus-visible:outline-none'
        >
          {uploader.uploading ? (
            <Loader2 aria-hidden='true' className='size-6 animate-spin' />
          ) : (
            <ImagePlus
              aria-hidden='true'
              className='text-muted-foreground size-6'
            />
          )}
          <span className='text-sm font-medium'>
            {t('Upload a cover image')}
          </span>
          <span className='text-muted-foreground text-xs'>
            {t('JPEG, PNG, or WebP, up to 5 MiB.')}
          </span>
        </button>
      )}
      {props.value && (
        <Button
          type='button'
          variant='outline'
          size='sm'
          onClick={() => inputRef.current?.click()}
          disabled={uploader.uploading}
        >
          {uploader.uploading ? (
            <Loader2 aria-hidden='true' className='animate-spin' />
          ) : (
            <Upload aria-hidden='true' />
          )}
          {t('Replace cover')}
        </Button>
      )}
      <input
        ref={inputRef}
        type='file'
        accept='image/jpeg,image/png,image/webp'
        className='sr-only'
        aria-label={t('Project cover image')}
        onChange={(event) => {
          void selectFile(event.target.files?.[0])
          event.target.value = ''
        }}
      />
      {uploader.error && (
        <p role='alert' className='text-destructive text-sm'>
          {uploader.error}
        </p>
      )}
    </div>
  )
}
type ProjectScreenshotsUploaderProps = {
  value: ProjectImageInput[]
  onChange: (value: ProjectImageInput[]) => void
}

export function ProjectScreenshotsUploader(
  props: ProjectScreenshotsUploaderProps
) {
  const { t } = useTranslation()
  const inputRef = useRef<HTMLInputElement>(null)
  const uploader = useProjectImageUpload()
  const remaining = PROJECTS_MAX_IMAGES - props.value.length

  const move = (from: number, to: number) => {
    if (to < 0 || to >= props.value.length) return
    const next = [...props.value]
    const [item] = next.splice(from, 1)
    next.splice(to, 0, item)
    props.onChange(next)
  }

  const selectFiles = async (files: FileList | null) => {
    if (!files?.length) return
    uploader.clearError()
    const selected = [...files].slice(0, remaining)
    const uploaded: ProjectImageInput[] = []
    const existing = new Set(props.value.map((image) => image.url))
    try {
      for (const file of selected) {
        const result = await uploader.upload(file)
        if (!existing.has(result.url)) {
          existing.add(result.url)
          uploaded.push({ url: result.url })
        }
      }
      props.onChange([...props.value, ...uploaded])
    } catch {
      if (uploaded.length > 0) {
        props.onChange([...props.value, ...uploaded])
      }
    }
  }

  return (
    <div className='space-y-3'>
      {props.value.length > 0 && (
        <div className='grid gap-3 sm:grid-cols-2'>
          {props.value.map((image, index) => (
            <div
              key={image.url}
              className='bg-muted group relative overflow-hidden rounded-lg border'
            >
              <img
                src={image.url}
                alt={t('Project screenshot {{index}}', { index: index + 1 })}
                className='aspect-video w-full object-cover'
              />
              <div className='absolute top-2 right-2 flex gap-1'>
                <Button
                  type='button'
                  variant='secondary'
                  size='icon-sm'
                  disabled={index === 0}
                  onClick={() => move(index, index - 1)}
                  aria-label={t('Move screenshot up')}
                >
                  <ArrowUp aria-hidden='true' />
                </Button>
                <Button
                  type='button'
                  variant='secondary'
                  size='icon-sm'
                  disabled={index === props.value.length - 1}
                  onClick={() => move(index, index + 1)}
                  aria-label={t('Move screenshot down')}
                >
                  <ArrowDown aria-hidden='true' />
                </Button>
                <Button
                  type='button'
                  variant='destructive'
                  size='icon-sm'
                  onClick={() =>
                    props.onChange(
                      props.value.filter((_, item) => item !== index)
                    )
                  }
                  aria-label={t('Remove screenshot')}
                >
                  <Trash2 aria-hidden='true' />
                </Button>
              </div>
            </div>
          ))}
        </div>
      )}

      {remaining > 0 && (
        <button
          type='button'
          onClick={() => inputRef.current?.click()}
          disabled={uploader.uploading}
          className='bg-muted/40 hover:bg-muted focus-visible:ring-ring/50 flex min-h-28 w-full flex-col items-center justify-center gap-2 rounded-xl border border-dashed p-5 text-center transition-colors focus-visible:ring-3 focus-visible:outline-none disabled:opacity-60'
        >
          {uploader.uploading ? (
            <Loader2 aria-hidden='true' className='size-5 animate-spin' />
          ) : (
            <Upload
              aria-hidden='true'
              className='text-muted-foreground size-5'
            />
          )}
          <span className='text-sm font-medium'>{t('Add screenshots')}</span>
          <span className='text-muted-foreground text-xs'>
            {t('{{remaining}} of {{max}} slots remaining', {
              remaining,
              max: PROJECTS_MAX_IMAGES,
            })}
          </span>
        </button>
      )}

      <input
        ref={inputRef}
        type='file'
        multiple
        accept='image/jpeg,image/png,image/webp'
        className='sr-only'
        aria-label={t('Project screenshots')}
        onChange={(event) => {
          void selectFiles(event.target.files)
          event.target.value = ''
        }}
      />
      {uploader.error && (
        <p role='alert' className='text-destructive text-sm'>
          {uploader.error}
        </p>
      )}
    </div>
  )
}
