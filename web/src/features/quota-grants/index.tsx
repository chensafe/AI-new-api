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
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { LuSave } from 'react-icons/lu'
import { toast } from 'sonner'

import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { useSystemOptions } from '@/features/system-settings/hooks/use-system-options'
import { useUpdateOption } from '@/features/system-settings/hooks/use-update-option'
import { formatQuotaWithCurrency } from '@/lib/currency'
import {
  getEditableQuotaStep,
  parseQuotaFromDollars,
  quotaUnitsToEditableAmount,
} from '@/lib/format'

type GrantPeriod = 'daily' | 'weekly' | 'monthly'

interface QuotaGrantSettings {
  enabled: boolean
  period: GrantPeriod
  amount: number
  clearZero: boolean
}

function readOption(
  options: Array<{ key: string; value: string }> | undefined,
  key: string
): string | undefined {
  return options?.find((option) => option.key === key)?.value
}

function parseQuotaGrantSettings(
  options: Array<{ key: string; value: string }> | undefined
): QuotaGrantSettings {
  const periodValue = readOption(options, 'QuotaGrantPeriod')
  return {
    enabled: readOption(options, 'QuotaGrantEnabled') === 'true',
    period:
      periodValue === 'daily' || periodValue === 'weekly'
        ? periodValue
        : 'monthly',
    amount: Number(readOption(options, 'QuotaGrantAmount') ?? '0') || 0,
    clearZero: readOption(options, 'QuotaGrantClearZero') === 'true',
  }
}

export function QuotaGrants() {
  const { t } = useTranslation()
  const { data: response, isLoading } = useSystemOptions()
  const updateOption = useUpdateOption()

  // useSystemOptions returns the response envelope; the option list is in .data.
  const settings = useMemo(
    () => parseQuotaGrantSettings(response?.data),
    [response]
  )
  const [enabled, setEnabled] = useState(settings.enabled)
  const [period, setPeriod] = useState<GrantPeriod>(settings.period)
  const [amount, setAmount] = useState(() =>
    String(quotaUnitsToEditableAmount(settings.amount))
  )
  const [clearZero, setClearZero] = useState(settings.clearZero)

  useEffect(() => {
    setEnabled(settings.enabled)
    setPeriod(settings.period)
    setAmount(String(quotaUnitsToEditableAmount(settings.amount)))
    setClearZero(settings.clearZero)
    // Resync the form whenever server-side options change.
  }, [settings])

  const amountQuota = parseQuotaFromDollars(Number(amount) || 0)
  const isDirty =
    enabled !== settings.enabled ||
    period !== settings.period ||
    amountQuota !== settings.amount ||
    clearZero !== settings.clearZero

  async function handleSave() {
    if (enabled && amountQuota <= 0) {
      toast.error(
        t('Quota grant amount must be greater than zero when enabled')
      )
      return
    }
    const updates: Array<{ key: string; value: string }> = []
    if (enabled !== settings.enabled) {
      updates.push({ key: 'QuotaGrantEnabled', value: String(enabled) })
    }
    if (period !== settings.period) {
      updates.push({ key: 'QuotaGrantPeriod', value: period })
    }
    if (amountQuota !== settings.amount) {
      updates.push({ key: 'QuotaGrantAmount', value: String(amountQuota) })
    }
    if (clearZero !== settings.clearZero) {
      updates.push({ key: 'QuotaGrantClearZero', value: String(clearZero) })
    }
    if (updates.length === 0) {
      toast.info(t('No changes to save'))
      return
    }
    for (const update of updates) {
      await updateOption.mutateAsync(update)
    }
  }

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>
        <span className='inline-flex min-w-0 items-center gap-2'>
          <span className='truncate'>{t('Quota Grants')}</span>
          <Badge variant='outline' className='shrink-0'>
            Root
          </Badge>
        </span>
      </SectionPageLayout.Title>
      <SectionPageLayout.Content>
        <Card>
          <CardHeader>
            <CardTitle>{t('Scheduled Quota Grant')}</CardTitle>
            <CardDescription>
              {t(
                'Quota is granted to all common users on schedule; administrators are excluded.'
              )}
            </CardDescription>
          </CardHeader>
          <CardContent className='space-y-6'>
            <div className='flex items-center justify-between gap-4'>
              <div className='space-y-1'>
                <Label>{t('Enable scheduled quota grant')}</Label>
                <p className='text-muted-foreground text-sm'>
                  {t('Grant is issued at most once per selected period.')}
                </p>
              </div>
              <Switch
                checked={enabled}
                onCheckedChange={setEnabled}
                disabled={isLoading}
              />
            </div>

            <div className='grid gap-4 sm:grid-cols-2'>
              <div className='space-y-2'>
                <Label>{t('Grant period')}</Label>
                <Select
                  items={[
                    { value: 'daily', label: t('Daily') },
                    { value: 'weekly', label: t('Weekly') },
                    { value: 'monthly', label: t('Monthly') },
                  ]}
                  value={period}
                  onValueChange={(value) => setPeriod(value as GrantPeriod)}
                  disabled={isLoading}
                >
                  <SelectTrigger className='w-full'>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent alignItemWithTrigger={false}>
                    <SelectGroup>
                      <SelectItem value='daily'>{t('Daily')}</SelectItem>
                      <SelectItem value='weekly'>{t('Weekly')}</SelectItem>
                      <SelectItem value='monthly'>{t('Monthly')}</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </div>
              <div className='space-y-2'>
                <Label>{t('Grant amount')}</Label>
                <Input
                  type='number'
                  min={0}
                  step={getEditableQuotaStep()}
                  value={amount}
                  onChange={(event) => setAmount(event.currentTarget.value)}
                  disabled={isLoading}
                />
                <p className='text-muted-foreground text-sm'>
                  {formatQuotaWithCurrency(amountQuota)}
                </p>
              </div>
            </div>

            <div className='flex items-center justify-between gap-4'>
              <div className='space-y-1'>
                <Label>{t('Clear remaining quota on grant')}</Label>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'When enabled, users’ unused quota is reset to zero before each grant; otherwise the grant is added on top.'
                  )}
                </p>
              </div>
              <Switch
                checked={clearZero}
                onCheckedChange={setClearZero}
                disabled={isLoading}
              />
            </div>

            <div className='flex justify-end'>
              <Button
                onClick={handleSave}
                disabled={!isDirty || updateOption.isPending || isLoading}
              >
                <LuSave className='size-4' />
                {t('Save')}
              </Button>
            </div>
          </CardContent>
        </Card>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
