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
import { parseExplicitCacheModels } from './explicit-cache-settings'

/**
 * Merge helper for pricing import JSON/CSV into system option maps.
 * Covers the same model set as the Model Pricing visual table
 * (price / ratio / cache / image / audio / billing mode+expr).
 */

export type MioRouterPricingImport = {
  model_ratio?: Record<string, number>
  completion_ratio?: Record<string, number>
  model_price?: Record<string, number>
  cache_ratio?: Record<string, number>
  create_cache_ratio?: Record<string, number>
  explicit_cache?: Record<string, boolean>
  explicit_cache_ratio?: Record<string, number>
  image_ratio?: Record<string, number>
  audio_ratio?: Record<string, number>
  audio_completion_ratio?: Record<string, number>
  billing_mode?: Record<string, string>
  billing_expr?: Record<string, string>
  notes?: Record<string, string>
  _meta?: Record<string, unknown>
}

export type MioRouterPricingMaps = {
  modelPrice: Record<string, number>
  modelRatio: Record<string, number>
  completionRatio: Record<string, number>
  cacheRatio: Record<string, number>
  createCacheRatio: Record<string, number>
  explicitCacheModels: string[]
  explicitCacheRatio: Record<string, number>
  imageRatio: Record<string, number>
  audioRatio: Record<string, number>
  audioCompletionRatio: Record<string, number>
  billingMode: Record<string, string>
  billingExpr: Record<string, string>
}

type NumberBucket =
  | 'modelPrice'
  | 'modelRatio'
  | 'completionRatio'
  | 'cacheRatio'
  | 'createCacheRatio'
  | 'explicitCacheRatio'
  | 'imageRatio'
  | 'audioRatio'
  | 'audioCompletionRatio'

type StringBucket = 'billingMode' | 'billingExpr'

export type MioRouterPricingMergeResult = MioRouterPricingMaps & {
  applied: Record<NumberBucket | StringBucket, string[]>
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
    cacheRatioJson?: string
    createCacheRatioJson?: string
    explicitCacheModelsJson?: string
    explicitCacheRatioJson?: string
    imageRatioJson?: string
    audioRatioJson?: string
    audioCompletionRatioJson?: string
    billingModeJson?: string
    billingExprJson?: string
  },
  options?: { overwrite?: boolean }
): MioRouterPricingMergeResult {
  const overwrite = options?.overwrite ?? true
  const modelPrice = parseNumberMap(current.modelPriceJson)
  const modelRatio = parseNumberMap(current.modelRatioJson)
  const completionRatio = parseNumberMap(current.completionRatioJson)
  const cacheRatio = parseNumberMap(current.cacheRatioJson)
  const createCacheRatio = parseNumberMap(current.createCacheRatioJson)
  const explicitCacheRatio = parseNumberMap(current.explicitCacheRatioJson)
  const explicitCacheModels = new Set(
    parseExplicitCacheModels(current.explicitCacheModelsJson)
  )
  const imageRatio = parseNumberMap(current.imageRatioJson)
  const audioRatio = parseNumberMap(current.audioRatioJson)
  const audioCompletionRatio = parseNumberMap(current.audioCompletionRatioJson)
  const billingMode = parseStringMap(current.billingModeJson)
  const billingExpr = parseStringMap(current.billingExprJson)

  const applied: MioRouterPricingMergeResult['applied'] = {
    modelPrice: [],
    modelRatio: [],
    completionRatio: [],
    cacheRatio: [],
    createCacheRatio: [],
    explicitCacheRatio: [],
    imageRatio: [],
    audioRatio: [],
    audioCompletionRatio: [],
    billingMode: [],
    billingExpr: [],
  }

  const applyNumber = (
    target: Record<string, number>,
    source: Record<string, number> | undefined,
    bucket: NumberBucket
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
    bucket: StringBucket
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
  applyNumber(cacheRatio, draft.cache_ratio, 'cacheRatio')
  applyNumber(createCacheRatio, draft.create_cache_ratio, 'createCacheRatio')
  applyNumber(explicitCacheRatio, draft.explicit_cache_ratio, 'explicitCacheRatio')
  if (draft.explicit_cache) {
    for (const [name, enabled] of Object.entries(draft.explicit_cache)) {
      if (!overwrite && explicitCacheModels.has(name) === enabled) {
        continue
      }
      if (enabled) explicitCacheModels.add(name)
      else explicitCacheModels.delete(name)
    }
  }
  applyNumber(imageRatio, draft.image_ratio, 'imageRatio')
  applyNumber(audioRatio, draft.audio_ratio, 'audioRatio')
  applyNumber(
    audioCompletionRatio,
    draft.audio_completion_ratio,
    'audioCompletionRatio'
  )
  applyString(billingMode, draft.billing_mode, 'billingMode')
  applyString(billingExpr, draft.billing_expr, 'billingExpr')

  return {
    modelPrice,
    modelRatio,
    completionRatio,
    cacheRatio,
    createCacheRatio,
    explicitCacheModels: [...explicitCacheModels].sort((a, b) =>
      a.localeCompare(b)
    ),
    explicitCacheRatio,
    imageRatio,
    audioRatio,
    audioCompletionRatio,
    billingMode,
    billingExpr,
    applied,
  }
}

export function countAppliedPricingEntries(
  applied: MioRouterPricingMergeResult['applied']
): number {
  return (
    applied.modelPrice.length +
    applied.modelRatio.length +
    applied.completionRatio.length +
    applied.cacheRatio.length +
    applied.createCacheRatio.length +
    applied.explicitCacheRatio.length +
    applied.imageRatio.length +
    applied.audioRatio.length +
    applied.audioCompletionRatio.length +
    applied.billingMode.length +
    applied.billingExpr.length
  )
}

export function stringifyPricingMap(map: Record<string, number>): string {
  return JSON.stringify(map, null, 2)
}

export function stringifyStringMap(map: Record<string, string>): string {
  return JSON.stringify(map, null, 2)
}
