import assert from 'node:assert/strict'
import { test } from 'node:test'
import { usageWindow } from '../components/console/overview/-usage.ts'

const record = (day, requests, prompt_tokens, completion_tokens) => ({ day, requests, prompt_tokens, completion_tokens })
const today = new Date(2024, 2, 1, 0, 5)
const records = [
  record('2024-02-16', 200, 400, 800),
  record('2024-02-17', 2, 11, 12),
  record('2024-02-24', 4, 8, 6),
  record('2024-03-01', 3, 2, 1),
]

test('7 and 14 local calendar days include today, retain the token split and exclude API window slack', () => {
  for (const [days, first, tokens] of [[7, '2024-02-24', 17], [14, '2024-02-17', 40]]) {
    const points = usageWindow(records, days, today)
    assert.equal(points.length, days)
    assert.equal(points[0].day, first)
    assert.equal(points.at(-1).day, '2024-03-01')
    assert.equal(points.at(-2).day, '2024-02-29')
    assert.equal(points.at(-2).total, 0)
    assert.deepEqual([points.at(-1).input, points.at(-1).output, points.at(-1).requests], [2, 1, 3])
    assert.equal(points.reduce((sum, point) => sum + point.total, 0), tokens)
  }
})

test('a week can have zero tokens while today has calls and the fortnight has tokens', () => {
  const data = [record('2024-02-20', 1, 5, 1), record('2024-03-01', 7, 0, 0)]
  const week = usageWindow(data, 7, today)
  assert.ok(week.every(point => point.total === 0))
  assert.equal(week.at(-1).requests, 7)
  assert.ok(usageWindow(data, 14, today).some(point => point.total === 6))
})

test('a missing current day is zero even when the previous calendar year has activity', () => {
  const week = usageWindow([record('2024-12-31', 42, 112, 68)], 7, new Date(2025, 0, 1, 0, 10))
  assert.equal(week[0].day, '2024-12-26')
  assert.equal(week.at(-2).total, 180)
  assert.equal(week.at(-1).requests, 0)
  assert.equal(week.at(-1).total, 0)
})
