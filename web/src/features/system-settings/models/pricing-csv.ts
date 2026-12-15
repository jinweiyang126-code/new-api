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

import type { MioRouterPricingImport } from './miorouter-pricing-import'

/** Columns aligned with JSON pricing import (plus optional notes). */
export const PRICING_CSV_HEADERS = [
  'model',
  'model_price',
  'model_ratio',
  'completion_ratio',
  'billing_mode',
  'billing_expr',
  'notes',
] as const

export type PricingCsvHeader = (typeof PRICING_CSV_HEADERS)[number]

export type PricingCsvMaps = {
  modelPrice?: Record<string, number>
  modelRatio?: Record<string, number>
  completionRatio?: Record<string, number>
  billingMode?: Record<string, string>
  billingExpr?: Record<string, string>
  notes?: Record<string, string>
}

function escapeCsvField(value: string): string {
  if (/[",\r\n]/.test(value)) {
    return `"${value.replace(/"/g, '""')}"`
  }
  return value
}

function formatOptionalNumber(value: number | undefined): string {
  if (value == null || !Number.isFinite(value)) return ''
  return String(value)
}

/**
 * RFC4180-ish CSV parser for a single line, respecting quoted fields.
 * Returns cell strings (unescaped).
 */
export function parseCsvLine(line: string): string[] {
  const cells: string[] = []
  let i = 0
  while (i <= line.length) {
    if (i === line.length) {
      cells.push('')
      break
    }
    if (line[i] === '"') {
      let value = ''
      i += 1
      while (i < line.length) {
        if (line[i] === '"') {
          if (line[i + 1] === '"') {
            value += '"'
            i += 2
            continue
          }
          i += 1
          break
        }
        value += line[i]
        i += 1
      }
      cells.push(value)
      if (line[i] === ',') {
        i += 1
        continue
      }
      break
    }
    const comma = line.indexOf(',', i)
    if (comma < 0) {
      cells.push(line.slice(i))
      break
    }
    cells.push(line.slice(i, comma))
    i = comma + 1
  }
  return cells
}

/** Split CSV text into logical rows (handles quoted newlines). */
export function splitCsvRows(text: string): string[] {
  const rows: string[] = []
  let current = ''
  let inQuotes = false
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i]
    if (ch === '"') {
      inQuotes = !inQuotes
      current += ch
      continue
    }
    if (!inQuotes && (ch === '\n' || ch === '\r')) {
      if (ch === '\r' && text[i + 1] === '\n') i += 1
      if (current.length > 0 || rows.length === 0) {
        rows.push(current)
      }
      current = ''
      continue
    }
    current += ch
  }
  if (current.length > 0) rows.push(current)
  return rows.filter((row, idx) => row.trim().length > 0 || idx === 0)
}

function normalizeHeader(raw: string): string {
  return raw.trim().toLowerCase().replace(/^\ufeff/, '')
}

/**
 * Build a CSV string from pricing option maps.
 * Includes every model name that appears in any map.
 */
export function pricingMapsToCsv(maps: PricingCsvMaps): string {
  const names = new Set<string>()
  for (const bucket of [
    maps.modelPrice,
    maps.modelRatio,
    maps.completionRatio,
    maps.billingMode,
    maps.billingExpr,
    maps.notes,
  ]) {
    if (!bucket) continue
    for (const name of Object.keys(bucket)) names.add(name)
  }
  const sorted = [...names].sort((a, b) => a.localeCompare(b))
  const lines = [PRICING_CSV_HEADERS.join(',')]
  for (const model of sorted) {
    const row = [
      escapeCsvField(model),
      escapeCsvField(formatOptionalNumber(maps.modelPrice?.[model])),
      escapeCsvField(formatOptionalNumber(maps.modelRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.completionRatio?.[model])),
      escapeCsvField(maps.billingMode?.[model] ?? ''),
      escapeCsvField(maps.billingExpr?.[model] ?? ''),
      escapeCsvField(maps.notes?.[model] ?? ''),
    ]
    lines.push(row.join(','))
  }
  return lines.join('\n') + '\n'
}

function parseOptionalNumber(raw: string): number | undefined {
  const s = raw.trim()
  if (!s) return undefined
  const n = Number.parseFloat(s)
  return Number.isFinite(n) ? n : undefined
}

/**
 * Parse pricing CSV into the same draft shape as JSON import.
 * Empty cells omit that field for the model (merge will leave existing values).
 */
export function parsePricingCsv(text: string): MioRouterPricingImport {
  const trimmed = text.replace(/^\ufeff/, '').trim()
  if (!trimmed) {
    throw new Error('CSV is empty')
  }
  const rows = splitCsvRows(trimmed)
  if (rows.length < 2) {
    throw new Error('CSV must include a header row and at least one data row')
  }
  const headerCells = parseCsvLine(rows[0]).map(normalizeHeader)
  const indexOf = (name: PricingCsvHeader) => headerCells.indexOf(name)
  const modelIdx = indexOf('model')
  if (modelIdx < 0) {
    throw new Error('CSV header must include a "model" column')
  }
  const priceIdx = indexOf('model_price')
  const ratioIdx = indexOf('model_ratio')
  const completionIdx = indexOf('completion_ratio')
  const modeIdx = indexOf('billing_mode')
  const exprIdx = indexOf('billing_expr')
  const notesIdx = indexOf('notes')

  const model_price: Record<string, number> = {}
  const model_ratio: Record<string, number> = {}
  const completion_ratio: Record<string, number> = {}
  const billing_mode: Record<string, string> = {}
  const billing_expr: Record<string, string> = {}
  const notes: Record<string, string> = {}

  for (let r = 1; r < rows.length; r += 1) {
    const cells = parseCsvLine(rows[r])
    const model = (cells[modelIdx] ?? '').trim()
    if (!model) continue

    if (priceIdx >= 0) {
      const n = parseOptionalNumber(cells[priceIdx] ?? '')
      if (n !== undefined) model_price[model] = n
    }
    if (ratioIdx >= 0) {
      const n = parseOptionalNumber(cells[ratioIdx] ?? '')
      if (n !== undefined) model_ratio[model] = n
    }
    if (completionIdx >= 0) {
      const n = parseOptionalNumber(cells[completionIdx] ?? '')
      if (n !== undefined) completion_ratio[model] = n
    }
    if (modeIdx >= 0) {
      const s = (cells[modeIdx] ?? '').trim()
      if (s) billing_mode[model] = s
    }
    if (exprIdx >= 0) {
      const s = (cells[exprIdx] ?? '').trim()
      if (s) billing_expr[model] = s
    }
    if (notesIdx >= 0) {
      const s = (cells[notesIdx] ?? '').trim()
      if (s) notes[model] = s
    }
  }

  const draft: MioRouterPricingImport = {}
  if (Object.keys(model_price).length) draft.model_price = model_price
  if (Object.keys(model_ratio).length) draft.model_ratio = model_ratio
  if (Object.keys(completion_ratio).length)
    draft.completion_ratio = completion_ratio
  if (Object.keys(billing_mode).length) draft.billing_mode = billing_mode
  if (Object.keys(billing_expr).length) draft.billing_expr = billing_expr
  if (Object.keys(notes).length) draft.notes = notes

  if (
    !draft.model_price &&
    !draft.model_ratio &&
    !draft.completion_ratio &&
    !draft.billing_mode &&
    !draft.billing_expr
  ) {
    throw new Error('CSV contained no pricing fields')
  }
  return draft
}

export function downloadPricingCsv(csv: string, filename: string): void {
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}
