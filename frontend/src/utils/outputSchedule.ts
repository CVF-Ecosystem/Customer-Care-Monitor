// Workspace wall times must not depend on the browser's own timezone.
function formatter(zone: string): Intl.DateTimeFormat {
  return new Intl.DateTimeFormat('en-CA', { timeZone: zone, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' })
}
function partsAt(ms: number, fmt: Intl.DateTimeFormat): number[] {
  const parts = fmt.formatToParts(new Date(ms))
  return ['year', 'month', 'day', 'hour', 'minute', 'second'].map(k => Number(parts.find(p => p.type === k)?.value))
}
export function instantToWallMinute(value: string, zone: string | null): string | null {
  if (!zone) return null
  const ms = Date.parse(value)
  if (!Number.isFinite(ms)) return null
  try {
    const [y, m, d, h, minute] = partsAt(ms, formatter(zone))
    return `${String(y).padStart(4, '0')}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}T${String(h).padStart(2, '0')}:${String(minute).padStart(2, '0')}`
  } catch { return null }
}
export function wallMinuteToInstant(value: string, zone: string | null): string | null {
  if (!zone) return null
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(value)
  if (!match) return null
  const [year, month, day, hour, minute] = match.slice(1).map(Number)
  const target = Date.UTC(year, month - 1, day, hour, minute)
  const check = new Date(target)
  if (year < 100 || check.getUTCFullYear() !== year || check.getUTCMonth() !== month - 1 || check.getUTCDate() !== day || hour > 23 || minute > 59) return null
  try {
    const fmt = formatter(zone)
    const offsets = new Set<number>()
    // Sampling both sides of the wall time captures offset transitions, including non-hour changes.
    for (let delta = -36; delta <= 36; delta += 3) {
      const ms = target + delta * 3600000
      const [y, m, d, h, min, sec] = partsAt(ms, fmt)
      offsets.add(Date.UTC(y, m - 1, d, h, min, sec) - ms)
    }
    const matches = [...offsets].map(offset => target - offset).filter(ms => {
      const p = partsAt(ms, fmt)
      return p[0] === year && p[1] === month && p[2] === day && p[3] === hour && p[4] === minute && p[5] === 0
    })
    return new Set(matches).size === 1 ? new Date(matches[0]).toISOString() : null
  } catch { return null }
}
export function validOutputCron(value: string): boolean {
  const fields = value.trim().split(/\s+/)
  if (fields.length !== 5) return false
  const names: Record<number, Record<string, number>> = {
    3: { JAN: 1, FEB: 2, MAR: 3, APR: 4, MAY: 5, JUN: 6, JUL: 7, AUG: 8, SEP: 9, OCT: 10, NOV: 11, DEC: 12 },
    4: { SUN: 0, MON: 1, TUE: 2, WED: 3, THU: 4, FRI: 5, SAT: 6 },
  }
  const bounds = [[0, 59], [0, 23], [1, 31], [1, 12], [0, 6]]
  return fields.every((field, index) => field.toUpperCase().split(',').every(item => {
    const pieces = item.split('/')
    if (pieces.length > 2 || (pieces.length === 2 && (!/^\d+$/.test(pieces[1]) || Number(pieces[1]) < 1))) return false
    const span = pieces[0]
    if (span === '*' || span === '?') return true
    const ends = span.split('-')
    if (ends.length > 2 || ends.some(part => !part)) return false
    const values = ends.map(part => /^\d+$/.test(part) ? Number(part) : names[index]?.[part])
    if (values.some(v => v === undefined)) return false
    const numeric = values as number[]
    return numeric.every(v => v >= bounds[index][0] && v <= bounds[index][1]) && (numeric.length === 1 || numeric[0] <= numeric[1])
  }))
}
export function outputTuple(mode: string, cron: string, wall: string, zone: string | null) {
  if (mode === 'none' || mode === 'instant') return { output_schedule: mode, output_cron: '', output_at: null }
  if (mode === 'cron' && zone && validOutputCron(cron)) return { output_schedule: mode, output_cron: cron.trim(), output_at: null }
  if (mode === 'scheduled') {
    const at = wallMinuteToInstant(wall, zone)
    if (at) return { output_schedule: mode, output_cron: '', output_at: at }
  }
  return null
}
