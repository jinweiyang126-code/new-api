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
import { QUOTA_TYPE_VALUES } from '@/features/pricing/constants'
import { getDisplayGroupRatio } from '@/features/pricing/lib/model-helpers'
import {
  evalExprLocally,
  exprUsesTaskVars,
  type ExtraTokenValues,
} from '@/features/pricing/lib/tier-expr'
import type { PricingModel } from '@/features/pricing/types'
import { formatCurrencyFromUSD } from '@/lib/currency'

const EMPTY_EXTRA_TOKENS: ExtraTokenValues = {
  cacheReadTokens: 0,
  cacheCreateTokens: 0,
  cacheCreate1hTokens: 0,
  imageTokens: 0,
  imageOutputTokens: 0,
  audioInputTokens: 0,
  audioOutputTokens: 0,
}

export type EstimatedCostKind =
  | 'per_image'
  | 'per_second'
  | 'usage_based'
  | 'unknown'

export type EstimatedCost = {
  kind: EstimatedCostKind
  /** USD before display conversion; only set for priced kinds */
  usd?: number
  formatted?: string
}

/**
 * Map experience-center aspect ratio to dall-e pixel size used by backend
 * ImagePriceRatio (relaykit/dto/openai_image.go).
 */
export function mapAspectRatioToImageSize(aspectRatio: string): string {
  switch (aspectRatio) {
    case '16:9':
    case '4:3':
      return '1792x1024'
    case '9:16':
    case '3:4':
      return '1024x1792'
    case '1:1':
    default:
      return '1024x1024'
  }
}

/** Size × quality multiplier for dall-e fixed-price models. */
export function getImagePriceRatio(
  modelName: string,
  aspectRatio: string,
  quality = 'standard'
): number {
  if (!modelName.startsWith('dall-e')) return 1

  const size = mapAspectRatioToImageSize(aspectRatio)
  let sizeRatio = 1
  if (size === '256x256') sizeRatio = 0.4
  else if (size === '512x512') sizeRatio = 0.45
  else if (size === '1024x1024') sizeRatio = 1
  else if (size === '1024x1792' || size === '1792x1024') sizeRatio = 2

  let qualityRatio = 1
  if (modelName === 'dall-e-3' && quality === 'hd') {
    qualityRatio = size === '1024x1792' || size === '1792x1024' ? 1.5 : 2
  }

  return sizeRatio * qualityRatio
}

/**
 * Size multiplier for video task estimates.
 * - Sora: only 1792×1024 / 1024×1792 bump (adaptor.go).
 * - Berry / MioRouter mtree: 720p|1080p = 2× when model_price is 480p base.
 */
export function getVideoSizeMultiplier(
  resolution: string,
  aspectRatio: string,
  modelName?: string
): number {
  const lower = (modelName ?? '').toLowerCase()
  if (lower.includes('video_happywan')) {
    const r = resolution.toLowerCase()
    if (r === '4k') return 8
    if (r === '1080p') return 4
    if (r === '720p') return 2
    return 1
  }
  if (lower.includes('berry') || lower.includes('mtree/')) {
    const r = resolution.toLowerCase()
    if (r === '720p' || r === '1080p') return 2
    return 1
  }
  const size = mapVideoPixelSize(resolution, aspectRatio)
  if (size === '1792x1024' || size === '1024x1792') return 1.666667
  return 1
}

export function mapVideoPixelSize(
  resolution: string,
  aspectRatio: string
): string {
  const landscape = aspectRatio === '16:9' || aspectRatio === '4:3'
  const portrait = aspectRatio === '9:16' || aspectRatio === '3:4'
  const res = resolution.trim().toLowerCase()

  if (landscape) {
    if (res === '4k') return '3840x2160'
    if (res === '2k') return '2560x1440'
    if (res === '1080p') return '1920x1080'
    if (res === '480p') return '854x480'
    return '1280x720'
  }
  if (portrait) {
    if (res === '4k') return '2160x3840'
    if (res === '2k') return '1440x2560'
    if (res === '1080p') return '1080x1920'
    if (res === '480p') return '480x854'
    return '720x1280'
  }
  if (res === '4k') return '2160x2160'
  if (res === '2k') return '1440x1440'
  if (res === '1080p') return '1080x1080'
  if (res === '480p') return '480x480'
  return '720x720'
}

function formatUsd(usd: number): string {
  return formatCurrencyFromUSD(usd, {
    digitsLarge: 4,
    digitsSmall: 4,
    abbreviate: false,
  })
}

function resolveGroupRatio(model: PricingModel, userGroup?: string): number {
  return getDisplayGroupRatio(model, userGroup)
}

/**
 * Per-image estimate for fixed-price image models.
 * Mirrors: model_price × ImagePriceRatio × group_ratio (n billed separately).
 */
export function estimateImageUnitCost(params: {
  model?: PricingModel
  userGroup?: string
  aspectRatio: string
  quality?: string
}): EstimatedCost {
  const { model, userGroup, aspectRatio, quality } = params
  if (!model) return { kind: 'unknown' }

  if (model.quota_type !== QUOTA_TYPE_VALUES.REQUEST) {
    return { kind: 'usage_based' }
  }

  const groupRatio = resolveGroupRatio(model, userGroup)
  const imageRatio = getImagePriceRatio(model.model_name, aspectRatio, quality)
  const usd = (model.model_price || 0) * groupRatio * imageRatio
  return { kind: 'per_image', usd, formatted: formatUsd(usd) }
}

/**
 * Per-second estimate for task video models.
 * Prefers tiered task expr (USD) when configured; else model_price × size.
 */
export function estimateVideoUnitCost(params: {
  model?: PricingModel
  userGroup?: string
  resolution: string
  aspectRatio: string
  /** Preview duration in seconds; default 1 so display stays “/ second”. */
  seconds?: number
  hdr?: boolean
}): EstimatedCost {
  const {
    model,
    userGroup,
    resolution,
    aspectRatio,
    seconds = 1,
    hdr = false,
  } = params
  if (!model) return { kind: 'unknown' }

  const groupRatio = resolveGroupRatio(model, userGroup)
  const expr = model.billing_expr || ''
  if (model.billing_mode === 'tiered_expr' && expr && exprUsesTaskVars(expr)) {
    const evaluated = evalExprLocally(expr, 0, 0, EMPTY_EXTRA_TOKENS, {
      seconds,
      duration: seconds,
      // t2v preview: no input video; bill output duration only.
      inputSeconds: 0,
      outputSeconds: seconds,
      resolution,
      imageCount: 1,
      hdr: hdr ? 1 : 0,
    })
    if (!evaluated.error) {
      const usd = evaluated.cost * groupRatio
      // When previewing 1s, keep /second wording; otherwise still show unit cost.
      const perSecond = seconds > 0 ? usd / seconds : usd
      return {
        kind: 'per_second',
        usd: perSecond,
        formatted: formatUsd(perSecond),
      }
    }
  }

  if (model.quota_type !== QUOTA_TYPE_VALUES.REQUEST) {
    const sizeMult = getVideoSizeMultiplier(
      resolution,
      aspectRatio,
      model.model_name
    )
    const usd = (model.model_ratio / 2) * groupRatio * sizeMult
    return { kind: 'per_second', usd, formatted: formatUsd(usd) }
  }

  const sizeMult = getVideoSizeMultiplier(
    resolution,
    aspectRatio,
    model.model_name
  )
  const usd = (model.model_price || 0) * groupRatio * sizeMult
  return { kind: 'per_second', usd, formatted: formatUsd(usd) }
}

export function findPricingModel(
  models: PricingModel[],
  modelName: string
): PricingModel | undefined {
  return models.find((m) => m.model_name === modelName)
}

export function filterModelsByEndpoint(
  models: PricingModel[],
  endpoint: string
): PricingModel[] {
  return models.filter((m) =>
    (m.supported_endpoint_types ?? []).includes(endpoint)
  )
}
