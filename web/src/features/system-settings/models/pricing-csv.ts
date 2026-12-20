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

/**
 * Columns aligned with Model Pricing visual table + JSON import.
 * Older CSVs without the new ratio columns still parse (missing cols = omit).
 */
export const PRICING_CSV_HEADERS = [
  'model',
  'model_price',
  'model_ratio',
  'completion_ratio',
  'cache_ratio',
  'create_cache_ratio',
  'explicit_cache',
  'explicit_cache_ratio',
  'image_ratio',
  'audio_ratio',
  'audio_completion_ratio',
  'billing_mode',
  'billing_expr',
  'notes',
] as const

export type PricingCsvHeader = (typeof PRICING_CSV_HEADERS)[number]

export type PricingCsvMaps = {
  modelPrice?: Record<string, number>
  modelRatio?: Record<string, number>
  completionRatio?: Record<string, number>
  cacheRatio?: Record<string, number>
  createCacheRatio?: Record<string, number>
  explicitCacheModels?: string[]
  explicitCacheRatio?: Record<string, number>
  imageRatio?: Record<string, number>
  audioRatio?: Record<string, number>
  audioCompletionRatio?: Record<string, number>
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
 * Includes every model name that appears in any map (same union as UI table).
 */
export function pricingMapsToCsv(maps: PricingCsvMaps): string {
  const names = new Set<string>()
  for (const bucket of [
    maps.modelPrice,
    maps.modelRatio,
    maps.completionRatio,
    maps.cacheRatio,
    maps.createCacheRatio,
    maps.explicitCacheRatio,
    maps.imageRatio,
    maps.audioRatio,
    maps.audioCompletionRatio,
    maps.billingMode,
    maps.billingExpr,
    maps.notes,
  ]) {
    if (!bucket) continue
    for (const name of Object.keys(bucket)) names.add(name)
  }
  for (const name of maps.explicitCacheModels ?? []) names.add(name)
  const sorted = [...names].sort((a, b) => a.localeCompare(b))
  const explicitCacheSet = new Set(maps.explicitCacheModels ?? [])
  const lines = [PRICING_CSV_HEADERS.join(',')]
  for (const model of sorted) {
    const row = [
      escapeCsvField(model),
      escapeCsvField(formatOptionalNumber(maps.modelPrice?.[model])),
      escapeCsvField(formatOptionalNumber(maps.modelRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.completionRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.cacheRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.createCacheRatio?.[model])),
      escapeCsvField(explicitCacheSet.has(model) ? '1' : ''),
      escapeCsvField(formatOptionalNumber(maps.explicitCacheRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.imageRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.audioRatio?.[model])),
      escapeCsvField(formatOptionalNumber(maps.audioCompletionRatio?.[model])),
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

function putNumber(
  target: Record<string, number>,
  model: string,
  raw: string
) {
  const n = parseOptionalNumber(raw)
  if (n !== undefined) target[model] = n
}

/**
 * Parse pricing CSV into the same draft shape as JSON import.
 * Empty cells omit that field for the model (merge will leave existing values).
 * Unknown / missing columns are ignored (backward compatible with short headers).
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
  const indexOf = (name: string) => headerCells.indexOf(name)
  const modelIdx = indexOf('model')
  if (modelIdx < 0) {
    throw new Error('CSV header must include a "model" column')
  }

  const col = {
    model_price: indexOf('model_price'),
    model_ratio: indexOf('model_ratio'),
    completion_ratio: indexOf('completion_ratio'),
    cache_ratio: indexOf('cache_ratio'),
    create_cache_ratio: indexOf('create_cache_ratio'),
    explicit_cache: indexOf('explicit_cache'),
    explicit_cache_ratio: indexOf('explicit_cache_ratio'),
    image_ratio: indexOf('image_ratio'),
    audio_ratio: indexOf('audio_ratio'),
    audio_completion_ratio: indexOf('audio_completion_ratio'),
    billing_mode: indexOf('billing_mode'),
    billing_expr: indexOf('billing_expr'),
    notes: indexOf('notes'),
  }

  const model_price: Record<string, number> = {}
  const model_ratio: Record<string, number> = {}
  const completion_ratio: Record<string, number> = {}
  const cache_ratio: Record<string, number> = {}
  const create_cache_ratio: Record<string, number> = {}
  const explicit_cache: Record<string, boolean> = {}
  const explicit_cache_ratio: Record<string, number> = {}
  const image_ratio: Record<string, number> = {}
  const audio_ratio: Record<string, number> = {}
  const audio_completion_ratio: Record<string, number> = {}
  const billing_mode: Record<string, string> = {}
  const billing_expr: Record<string, string> = {}
  const notes: Record<string, string> = {}

  for (let r = 1; r < rows.length; r += 1) {
    const cells = parseCsvLine(rows[r])
    const model = (cells[modelIdx] ?? '').trim()
    if (!model) continue

    if (col.model_price >= 0)
      putNumber(model_price, model, cells[col.model_price] ?? '')
    if (col.model_ratio >= 0)
      putNumber(model_ratio, model, cells[col.model_ratio] ?? '')
    if (col.completion_ratio >= 0)
      putNumber(completion_ratio, model, cells[col.completion_ratio] ?? '')
    if (col.cache_ratio >= 0)
      putNumber(cache_ratio, model, cells[col.cache_ratio] ?? '')
    if (col.create_cache_ratio >= 0)
      putNumber(create_cache_ratio, model, cells[col.create_cache_ratio] ?? '')
    if (col.explicit_cache >= 0) {
      const raw = (cells[col.explicit_cache] ?? '').trim().toLowerCase()
      if (raw === '1' || raw === 'true' || raw === 'yes') {
        explicit_cache[model] = true
      } else if (raw === '0' || raw === 'false' || raw === 'no') {
        explicit_cache[model] = false
      }
    }
    if (col.explicit_cache_ratio >= 0)
      putNumber(
        explicit_cache_ratio,
        model,
        cells[col.explicit_cache_ratio] ?? ''
      )
    if (col.image_ratio >= 0)
      putNumber(image_ratio, model, cells[col.image_ratio] ?? '')
    if (col.audio_ratio >= 0)
      putNumber(audio_ratio, model, cells[col.audio_ratio] ?? '')
    if (col.audio_completion_ratio >= 0)
      putNumber(
        audio_completion_ratio,
        model,
        cells[col.audio_completion_ratio] ?? ''
      )
    if (col.billing_mode >= 0) {
      const s = (cells[col.billing_mode] ?? '').trim()
      if (s) billing_mode[model] = s
    }
    if (col.billing_expr >= 0) {
      const s = (cells[col.billing_expr] ?? '').trim()
      if (s) billing_expr[model] = s
    }
    if (col.notes >= 0) {
      const s = (cells[col.notes] ?? '').trim()
      if (s) notes[model] = s
    }
  }

  const draft: MioRouterPricingImport = {}
  if (Object.keys(model_price).length) draft.model_price = model_price
  if (Object.keys(model_ratio).length) draft.model_ratio = model_ratio
  if (Object.keys(completion_ratio).length)
    draft.completion_ratio = completion_ratio
  if (Object.keys(cache_ratio).length) draft.cache_ratio = cache_ratio
  if (Object.keys(create_cache_ratio).length)
    draft.create_cache_ratio = create_cache_ratio
  if (Object.keys(explicit_cache).length) draft.explicit_cache = explicit_cache
  if (Object.keys(explicit_cache_ratio).length)
    draft.explicit_cache_ratio = explicit_cache_ratio
  if (Object.keys(image_ratio).length) draft.image_ratio = image_ratio
  if (Object.keys(audio_ratio).length) draft.audio_ratio = audio_ratio
  if (Object.keys(audio_completion_ratio).length)
    draft.audio_completion_ratio = audio_completion_ratio
  if (Object.keys(billing_mode).length) draft.billing_mode = billing_mode
  if (Object.keys(billing_expr).length) draft.billing_expr = billing_expr
  if (Object.keys(notes).length) draft.notes = notes

  if (
    !draft.model_price &&
    !draft.model_ratio &&
    !draft.completion_ratio &&
    !draft.cache_ratio &&
    !draft.create_cache_ratio &&
    !draft.explicit_cache &&
    !draft.explicit_cache_ratio &&
    !draft.image_ratio &&
    !draft.audio_ratio &&
    !draft.audio_completion_ratio &&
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
