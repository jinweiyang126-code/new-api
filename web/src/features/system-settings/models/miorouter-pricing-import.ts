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

/**
 * Merge helper for docs/testing/miorouter-mtree-pricing-import.json into
 * system option JSON maps (ModelPrice / ModelRatio / CompletionRatio /
 * BillingMode / BillingExpr).
 */

export type MioRouterPricingImport = {
  model_ratio?: Record<string, number>
  completion_ratio?: Record<string, number>
  model_price?: Record<string, number>
  billing_mode?: Record<string, string>
  billing_expr?: Record<string, string>
  notes?: Record<string, string>
  _meta?: Record<string, unknown>
}

export type MioRouterPricingMaps = {
  modelPrice: Record<string, number>
  modelRatio: Record<string, number>
  completionRatio: Record<string, number>
  billingMode: Record<string, string>
  billingExpr: Record<string, string>
}

export type MioRouterPricingMergeResult = MioRouterPricingMaps & {
  applied: {
    modelPrice: string[]
    modelRatio: string[]
    completionRatio: string[]
    billingMode: string[]
    billingExpr: string[]
  }
}

function parseNumberMap(raw: string | undefined): Record<string, number> {
  if (!raw || !raw.trim()) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const out: Record<string, number> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      const n = typeof v === 'number' ? v : Number.parseFloat(String(v))
      if (Number.isFinite(n)) out[k] = n
    }
    return out
  } catch {
    return {}
  }
}

function parseStringMap(raw: string | undefined): Record<string, string> {
  if (!raw || !raw.trim()) return {}
  try {
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const out: Record<string, string> = {}
    for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
      if (v == null) continue
      const s = String(v).trim()
      if (s) out[k] = s
    }
    return out
  } catch {
    return {}
  }
}

export function parseMioRouterPricingImport(
  raw: string
): MioRouterPricingImport {
  const parsed = JSON.parse(raw) as MioRouterPricingImport
  if (!parsed || typeof parsed !== 'object') {
    throw new Error('Import JSON must be an object')
  }
  return parsed
}

/**
 * Merge import draft into existing option maps.
 * - overwrite=true replaces keys present in the draft
 * - overwrite=false only fills missing keys
 */
export function mergeMioRouterPricingImport(
  draft: MioRouterPricingImport,
  current: {
    modelPriceJson?: string
    modelRatioJson?: string
    completionRatioJson?: string
    billingModeJson?: string
    billingExprJson?: string
  },
  options?: { overwrite?: boolean }
): MioRouterPricingMergeResult {
  const overwrite = options?.overwrite ?? true
  const modelPrice = parseNumberMap(current.modelPriceJson)
  const modelRatio = parseNumberMap(current.modelRatioJson)
  const completionRatio = parseNumberMap(current.completionRatioJson)
  const billingMode = parseStringMap(current.billingModeJson)
  const billingExpr = parseStringMap(current.billingExprJson)

  const applied = {
    modelPrice: [] as string[],
    modelRatio: [] as string[],
    completionRatio: [] as string[],
    billingMode: [] as string[],
    billingExpr: [] as string[],
  }

  const applyNumber = (
    target: Record<string, number>,
    source: Record<string, number> | undefined,
    bucket: 'modelPrice' | 'modelRatio' | 'completionRatio'
  ) => {
    if (!source) return
    for (const [name, value] of Object.entries(source)) {
      if (!Number.isFinite(value)) continue
      if (!overwrite && Object.prototype.hasOwnProperty.call(target, name)) {
        continue
      }
      target[name] = value
      applied[bucket].push(name)
    }
  }

  const applyString = (
    target: Record<string, string>,
    source: Record<string, string> | undefined,
    bucket: 'billingMode' | 'billingExpr'
  ) => {
    if (!source) return
    for (const [name, value] of Object.entries(source)) {
      const s = String(value ?? '').trim()
      if (!s) continue
      if (!overwrite && Object.prototype.hasOwnProperty.call(target, name)) {
        continue
      }
      target[name] = s
      applied[bucket].push(name)
    }
  }

  applyNumber(modelPrice, draft.model_price, 'modelPrice')
  applyNumber(modelRatio, draft.model_ratio, 'modelRatio')
  applyNumber(completionRatio, draft.completion_ratio, 'completionRatio')
  applyString(billingMode, draft.billing_mode, 'billingMode')
  applyString(billingExpr, draft.billing_expr, 'billingExpr')

  return {
    modelPrice,
    modelRatio,
    completionRatio,
    billingMode,
    billingExpr,
    applied,
  }
}

export function stringifyPricingMap(map: Record<string, number>): string {
  return JSON.stringify(map, null, 2)
}

export function stringifyStringMap(map: Record<string, string>): string {
  return JSON.stringify(map, null, 2)
}
