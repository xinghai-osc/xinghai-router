import type { DailyUsageRecord } from '~/src/api'

export type ChartPeriod = 7 | 14

export function dayKey(date: Date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

export function usageWindow(records: DailyUsageRecord[], days: ChartPeriod, today: Date) {
  const byDay = new Map(records.map(record => [record.day, record]))
  return Array.from({ length: days }, (_, index) => {
    const date = new Date(today)
    date.setDate(date.getDate() - (days - 1) + index)
    const day = dayKey(date)
    const record = byDay.get(day)
    const input = record?.prompt_tokens ?? 0
    const output = record?.completion_tokens ?? 0
    return { day, date, input, output, total: input + output, requests: record?.requests ?? 0 }
  })
}

export type UsageDay = ReturnType<typeof usageWindow>[number]
