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
import { Ban, CheckCircle2, RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { handleServerError } from '@/lib/handle-server-error'

import { updateUserQuotaGrantMode } from '../../api'
import type { User } from '../../types'

interface Props {
  open: boolean
  onOpenChange: (open: boolean) => void
  user: Pick<User, 'id' | 'username' | 'quota_grant_mode'> | null
  onSuccess?: () => void
}

const MODE_OPTIONS = [
  {
    value: 0,
    titleKey: 'Follow global setting',
    descriptionKey: 'Receive the scheduled grant only when it is enabled globally.',
    icon: RefreshCw,
  },
  {
    value: 1,
    titleKey: 'Always enabled',
    descriptionKey: 'Receive the scheduled grant even when it is disabled globally.',
    icon: CheckCircle2,
  },
  {
    value: 2,
    titleKey: 'Always disabled',
    descriptionKey: 'Never receive the scheduled grant, even when it is enabled globally.',
    icon: Ban,
  },
] as const

export function UserQuotaGrantDialog({
  open,
  onOpenChange,
  user,
  onSuccess,
}: Props) {
  const { t } = useTranslation()
  const [mode, setMode] = useState('0')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open) setMode(String(user?.quota_grant_mode ?? 0))
  }, [open, user])

  const handleSave = async () => {
    if (!user) return
    setSaving(true)
    try {
      const result = await updateUserQuotaGrantMode(user.id, Number(mode))
      if (result.success) {
        toast.success(t('Scheduled quota grant setting updated'))
        onOpenChange(false)
        onSuccess?.()
      } else {
        handleServerError(result, t('Failed to update scheduled quota grant'))
      }
    } catch (error) {
      handleServerError(error, t('Failed to update scheduled quota grant'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('Scheduled Quota Grant')}
      description={t(
        'Choose whether {{username}} receives the scheduled quota grant.',
        { username: user?.username ?? '' }
      )}
      contentClassName='sm:max-w-lg'
      footer={
        <>
          <Button
            variant='outline'
            onClick={() => onOpenChange(false)}
            disabled={saving}
          >
            {t('Cancel')}
          </Button>
          <Button onClick={handleSave} disabled={saving || !user}>
            {t('Save')}
          </Button>
        </>
      }
    >
      <RadioGroup value={mode} onValueChange={setMode} className='gap-2'>
        {MODE_OPTIONS.map(({ value, titleKey, descriptionKey, icon: Icon }) => {
          const id = `quota-grant-mode-${value}`
          return (
            <Label
              key={value}
              htmlFor={id}
              className='hover:border-primary/40 focus-within:border-primary/50 has-data-[checked]:border-primary has-data-[checked]:ring-primary/20 group bg-card border-muted flex cursor-pointer items-center gap-3 rounded-lg border p-3 font-normal transition-all has-data-[checked]:ring-2'
            >
              <RadioGroupItem id={id} value={String(value)} />
              <div className='min-w-0 flex-1'>
                <p className='text-sm font-medium'>{t(titleKey)}</p>
                <p className='text-muted-foreground mt-1 text-sm'>
                  {t(descriptionKey)}
                </p>
              </div>
              <Icon className='text-muted-foreground/70 group-hover:text-primary group-has-data-[checked]:text-primary size-5 shrink-0 transition' />
            </Label>
          )
        })}
      </RadioGroup>
    </Dialog>
  )
}
