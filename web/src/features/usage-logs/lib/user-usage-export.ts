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
import dayjs from '@/lib/dayjs'

import type { UserUsageSummary } from '../types'
import { toCsvLine } from './export'

type Translate = (key: string, options?: Record<string, unknown>) => string

export function getDefaultUserUsageRange(now: Date = new Date()): {
  start: Date
  end: Date
} {
  return {
    start: new Date(now.getFullYear(), now.getMonth(), 1),
    end: new Date(now.getFullYear(), now.getMonth() + 1, 1),
  }
}

export function getUserUsageCsvLines(
  summaries: UserUsageSummary[],
  range: { start: Date; end: Date },
  t: Translate
): string[] {
  return [
    toCsvLine([
      t('Statistics start time'),
      dayjs(range.start).format('YYYY-MM-DD HH:mm:ss'),
    ]),
    toCsvLine([
      t('Statistics end time'),
      dayjs(range.end).format('YYYY-MM-DD HH:mm:ss'),
    ]),
    toCsvLine([
      t('User ID'),
      t('Name'),
      t('Student ID'),
      t('Input Tokens'),
      t('Cache Hits'),
      t('Output Tokens'),
      t('Total Tokens'),
    ]),
    ...summaries.map((summary) =>
      toCsvLine([
        String(summary.user_id),
        summary.name,
        summary.student_id,
        String(summary.input_tokens),
        String(summary.cache_hit_tokens),
        String(summary.output_tokens),
        String(summary.total_tokens),
      ])
    ),
  ]
}

export function getUserUsageFilename(range: {
  start: Date
  end: Date
}): string {
  return `user-usage-${dayjs(range.start).format('YYYYMMDD')}-${dayjs(range.end).format('YYYYMMDD')}.csv`
}
