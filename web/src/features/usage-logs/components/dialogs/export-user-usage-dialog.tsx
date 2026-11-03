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
import { Loader2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { useStatus } from '@/hooks/use-status'
import { handleServerError } from '@/lib/handle-server-error'

import { exportUserUsage } from '../../api'
import { downloadCsv } from '../../lib/export'
import {
  getDefaultUserUsageRange,
  getUserUsageCsvLines,
  getUserUsageFilename,
} from '../../lib/user-usage-export'
import { CompactDateTimeRangePicker } from '../compact-date-time-range-picker'
import { useLogsViewScope } from '../usage-logs-provider'

const DAY_MS = 24 * 60 * 60 * 1000
const DEFAULT_MAX_RANGE_DAYS = 365

export function ExportUserUsageDialog() {
  const { t } = useTranslation()
  const { canManageScope, isAdminView } = useLogsViewScope()
  const { status } = useStatus()
  const [open, setOpen] = useState(false)
  const [range, setRange] = useState<{ start?: Date; end?: Date }>({})
  const [exporting, setExporting] = useState(false)
  const abortRef = useRef<AbortController | null>(null)

  if (!canManageScope || !isAdminView) return null

  const maxDays = status?.log_max_range_days || DEFAULT_MAX_RANGE_DAYS
  const startMs = range.start?.getTime()
  const endMs = range.end?.getTime()
  let rangeError: string | null = null
  if (startMs !== undefined && endMs !== undefined) {
    if (endMs <= startMs) {
      rangeError = t('End time must be after start time')
    } else if (Math.min(endMs, Date.now()) - startMs > maxDays * DAY_MS) {
      rangeError = t('The time range cannot exceed {{days}} days', {
        days: maxDays,
      })
    }
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (nextOpen) {
      setRange(getDefaultUserUsageRange())
    } else {
      abortRef.current?.abort()
    }
    setOpen(nextOpen)
  }

  const handleExport = async () => {
    if (!range.start || !range.end) return
    const controller = new AbortController()
    abortRef.current = controller
    setExporting(true)
    try {
      const summaries = await exportUserUsage(
        {
          start_timestamp: Math.floor(range.start.getTime() / 1000),
          end_timestamp: Math.floor(range.end.getTime() / 1000),
        },
        controller.signal
      )
      downloadCsv(
        getUserUsageFilename({ start: range.start, end: range.end }),
        getUserUsageCsvLines(
          summaries,
          { start: range.start, end: range.end },
          t
        )
      )
      toast.success(
        t('Exported usage for {{count}} users', { count: summaries.length })
      )
      setOpen(false)
    } catch (error) {
      handleServerError(error, t('Failed to export user usage'))
    } finally {
      abortRef.current = null
      setExporting(false)
    }
  }

  return (
    <Dialog
      open={open}
      onOpenChange={handleOpenChange}
      trigger={
        <Button type='button' variant='outline'>
          {t('Export user usage')}
        </Button>
      }
      title={t('Export user usage')}
      description={t('Choose a time range. Results are aggregated by user.')}
      contentClassName='sm:max-w-md'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            onClick={() => handleOpenChange(false)}
          >
            {t('Cancel')}
          </Button>
          <Button
            type='button'
            onClick={handleExport}
            disabled={!range.start || !range.end || !!rangeError || exporting}
            aria-busy={exporting}
          >
            {exporting && <Loader2 className='animate-spin' />}
            {t('Export')}
          </Button>
        </>
      }
    >
      <div className='space-y-2'>
        <CompactDateTimeRangePicker
          start={range.start}
          end={range.end}
          onChange={setRange}
        />
        {rangeError && (
          <p role='alert' className='text-destructive text-sm'>
            {rangeError}
          </p>
        )}
      </div>
    </Dialog>
  )
}
