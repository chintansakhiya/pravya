import type { WorkEntry, WorkStatus } from '~/types/erp'

const rupees = new Intl.NumberFormat('en-IN', { style: 'currency', currency: 'INR', minimumFractionDigits: 2 })

/** 12345650 becomes ₹1,23,456.50, and whole rupees drop the decimals */
export function inr(paise: number): string {
  return rupees.format(paise / 100).replace(/\.00$/, '')
}

/** Reads what someone typed, like "8.50" or "1,200". Returns null if it isn't an amount. */
export function toPaise(text: string): number | null {
  const match = /^(\d{1,9})(?:\.(\d{1,2}))?$/.exec(text.replace(/[,\s₹]/g, ''))
  if (!match) return null
  return Number(match[1]) * 100 + Number((match[2] ?? '').padEnd(2, '0'))
}

/** The text to start an amount field with */
export function paiseText(paise: number): string {
  return paise % 100 ? (paise / 100).toFixed(2) : String(paise / 100)
}

/** 24.5 becomes 24½ */
export function dayCount(days: number): string {
  const whole = Math.floor(days)
  if (days === whole) return String(whole)
  return whole ? `${whole}½` : '½'
}

const pad = (n: number) => String(n).padStart(2, '0')

export function isoDate(date: Date): string {
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

export function today(): string {
  return isoDate(new Date())
}

function localDate(iso: string): Date {
  const [y, m, d] = iso.split('-').map(Number)
  return new Date(y!, m! - 1, d!)
}

export function shortDate(iso: string): string {
  return localDate(iso).toLocaleDateString('en-IN', { day: 'numeric', month: 'short' })
}

export function longDate(iso: string): string {
  return localDate(iso).toLocaleDateString('en-IN', { day: 'numeric', month: 'long', year: 'numeric' })
}

export function period(from: string, to: string): string {
  return from === to ? shortDate(from) : `${shortDate(from)} to ${shortDate(to)}`
}

export const statusLabels: Record<WorkStatus, string> = {
  pending: 'Pending',
  in_progress: 'In progress',
  done: 'Done',
}

export function pieceLabel(piece: { name: string | null, grade: string | null }): string {
  return piece.grade ? `${piece.name}, grade ${piece.grade}` : (piece.name ?? '')
}

const plurals: Record<string, string> = { piece: 'pieces', set: 'sets', meter: 'meters' }

/** "9 pieces" or "2.5 kg" */
export function quantityLabel(quantity: number | null, unit: string | null): string {
  return `${quantity} ${quantity === 1 ? unit : (plurals[unit ?? ''] ?? unit)}`
}

/** What was done, in words: "Half day" or "25 pieces, Collar, grade A" */
export function workLabel(entry: WorkEntry): string {
  if (entry.pay_type === 'daily') return entry.days === 1 ? 'Full day' : 'Half day'
  return `${quantityLabel(entry.quantity, entry.rate_unit)}, ${pieceLabel({ name: entry.piece_name, grade: entry.quality_grade })}`
}
