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
import type { PricingModel } from '../types'
import { isTokenBasedModel } from './model-helpers'
import {
  parseTiersFromExpr,
  splitBillingExprAndRequestRules,
  usesChatTokenVars,
  usesTaskUsageVars,
} from './billing-expr'
import {
  evalExprLocally,
  exprUsesSplitDurationVars,
  exprUsesTaskVars,
  type ExtraTokenValues,
  type TaskUsageValues,
} from './tier-expr'

const EMPTY_EXTRAS: ExtraTokenValues = {
  cacheReadTokens: 0,
  cacheCreateTokens: 0,
  cacheCreate1hTokens: 0,
  imageTokens: 0,
  imageOutputTokens: 0,
  audioInputTokens: 0,
  audioOutputTokens: 0,
}

const RESOLUTION_EQ_RE = /\bresolution\s*==\s*(['"])([^'"]+)\1/g
const INPUT_IMAGE_COUNT_CMP_RE =
  /\binput_image_count\s*(?:>=|<=|==|!=|>|<)\s*(\d+)|\b(\d+)\s*(?:>=|<=|==|!=|>|<)\s*input_image_count\b/g
const UNMATCHED_RESOLUTION = '__task_default__'
const COMMON_DEFAULT_RESOLUTIONS = ['480p', '480P', '720p', '720P']
const COMMON_DEFAULT_IMAGE_RESOLUTIONS = ['1k', '1K', '2k', '2K', '4k', '4K']
const PRICE_EPSILON = 1e-9
const INPUT_IMAGE_PROBE_CAP = 32

export type TaskPriceOptions = {
  showRechargePrice?: boolean
  priceRate?: number
  usdExchangeRate?: number
  groupRatioMultiplier?: number
}

export type TaskPriceRow = {
  resolution: string | null
  inputPerSecond: number | null
  outputPerSecond: number | null
  perSecond: number | null
  perImage: number | null
  perInputImage: number | null
  inputImages: string | null
}

export type TaskPricingSummary = {
  rows: TaskPriceRow[]
  usesResolution: boolean
  usesSeconds: boolean
  usesSplitDuration: boolean
  usesImages: boolean
  usesInputImageTiers: boolean
  usesInputImageSurcharge: boolean
  splitInputOutput: boolean
}

function applyRechargeRate(
  price: number,
  showWithRecharge: boolean,
  priceRate: number,
  usdExchangeRate: number
): number {
  if (!showWithRecharge) return price
  return (price * priceRate) / usdExchangeRate
}

function applyDisplayAdjustments(
  amount: number | null,
  options: TaskPriceOptions
): number | null {
  if (amount == null) return null
  const groupRatio = options.groupRatioMultiplier ?? 1
  const priceRate = options.priceRate ?? 1
  const usdExchangeRate = options.usdExchangeRate ?? 1
  return applyRechargeRate(
    amount * groupRatio,
    options.showRechargePrice ?? false,
    priceRate,
    usdExchangeRate
  )
}

function stripExprVersion(expr: string): string {
  const match = expr.match(/^v\d+:([\s\S]*)$/)
  return match ? match[1] : expr
}

function collectNamedResolutions(expr: string): string[] {
  const found: string[] = []
  const seen = new Set<string>()
  RESOLUTION_EQ_RE.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = RESOLUTION_EQ_RE.exec(expr)) !== null) {
    const value = match[2]
    if (!value || seen.has(value)) continue
    seen.add(value)
    found.push(value)
  }
  return found
}

function resolutionSortValue(label: string): number {
  const progressive = label.match(/^(\d+)\s*p$/i)
  if (progressive) return Number(progressive[1])
  const kilo = label.match(/^(\d+)\s*k/i)
  if (kilo) return Number(kilo[1]) * 1000
  if (/4k/i.test(label)) return 2160
  if (/2k/i.test(label)) return 1440
  return Number.MAX_SAFE_INTEGER
}

function evalTaskCost(
  expr: string,
  usage: TaskUsageValues
): number | null {
  const result = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, usage)
  if (result.error) return null
  if (!Number.isFinite(result.cost)) return null
  return result.cost
}

function nearlyEqual(a: number, b: number): boolean {
  return Math.abs(a - b) <= PRICE_EPSILON
}

type ResolutionProbe = {
  label: string | null
  value: string
}

function resolutionProbeUsage(
  resolution: string,
  usesImages: boolean
): TaskUsageValues {
  if (usesImages) {
    return {
      seconds: 0,
      duration: 0,
      inputSeconds: 0,
      outputSeconds: 0,
      resolution,
      imageCount: 1,
      inputImageCount: 0,
      audio: 0,
    }
  }
  return {
    seconds: 1,
    duration: 1,
    inputSeconds: 1,
    outputSeconds: 1,
    resolution,
    imageCount: 0,
    inputImageCount: 0,
    audio: 0,
  }
}

function defaultResolutionCandidates(usesImages: boolean): string[] {
  if (!usesImages) return COMMON_DEFAULT_RESOLUTIONS
  return [...COMMON_DEFAULT_IMAGE_RESOLUTIONS, ...COMMON_DEFAULT_RESOLUTIONS]
}

function resolveResolutionProbes(
  expr: string,
  usesImages: boolean
): ResolutionProbe[] {
  if (!/\bresolution\b/.test(expr)) {
    return [{ label: null, value: '480p' }]
  }

  const named = collectNamedResolutions(expr)
  const probes: ResolutionProbe[] = named.map((resolution) => ({
    label: resolution,
    value: resolution,
  }))
  const fallbackCost = evalTaskCost(
    expr,
    resolutionProbeUsage(UNMATCHED_RESOLUTION, usesImages)
  )

  if (fallbackCost != null) {
    const namedCosts = named
      .map((resolution) =>
        evalTaskCost(expr, resolutionProbeUsage(resolution, usesImages))
      )
      .filter((cost): cost is number => cost != null)
    const matchesNamed = namedCosts.some((cost) =>
      nearlyEqual(cost, fallbackCost)
    )
    if (!matchesNamed) {
      const defaultValue =
        defaultResolutionCandidates(usesImages).find((candidate) => {
          if (named.includes(candidate)) return false
          const cost = evalTaskCost(
            expr,
            resolutionProbeUsage(candidate, usesImages)
          )
          return cost != null && nearlyEqual(cost, fallbackCost)
        }) ?? UNMATCHED_RESOLUTION
      const defaultLabel =
        defaultValue === UNMATCHED_RESOLUTION ? 'Default' : defaultValue
      if (!probes.some((probe) => probe.label === defaultLabel)) {
        probes.push({ label: defaultLabel, value: defaultValue })
      }
    }
  }

  if (probes.length === 0) {
    probes.push({ label: '480p', value: '480p' })
  }

  return [...probes].sort((a, b) => {
    const left = a.label || ''
    const right = b.label || ''
    const diff = resolutionSortValue(left) - resolutionSortValue(right)
    if (diff !== 0) return diff
    return left.localeCompare(right)
  })
}

function usageForResolution(
  resolution: string | null,
  overrides: TaskUsageValues
): TaskUsageValues {
  return {
    seconds: 0,
    duration: 0,
    inputSeconds: 0,
    outputSeconds: 0,
    resolution: resolution ?? '480p',
    imageCount: 0,
    inputImageCount: 0,
    audio: 0,
    ...overrides,
  }
}

function positiveOrNull(value: number | null): number | null {
  if (value == null || !Number.isFinite(value) || value <= PRICE_EPSILON) {
    return null
  }
  return value
}

function collectInputImageThresholds(expr: string): number[] {
  const found: number[] = []
  const seen = new Set<number>()
  INPUT_IMAGE_COUNT_CMP_RE.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = INPUT_IMAGE_COUNT_CMP_RE.exec(expr)) !== null) {
    const value = Number(match[1] || match[2])
    if (!Number.isFinite(value) || seen.has(value)) continue
    seen.add(value)
    found.push(value)
  }
  return found
}

function imageCostAt(
  expr: string,
  resolution: string,
  inputImageCount: number
): number | null {
  return evalTaskCost(
    expr,
    usageForResolution(resolution, {
      imageCount: 1,
      inputImageCount,
    })
  )
}

type ImageInputTier = {
  label: string
  perImage: number
}

type ImageInputPricing = {
  perImage: number | null
  perInputImage: number | null
  tiers: ImageInputTier[]
}

function analyzeImageInputPricing(
  expr: string,
  resolution: string
): ImageInputPricing {
  const usesInputImages = /\binput_image_count\b/.test(expr)
  const cost0 = imageCostAt(expr, resolution, 0)
  if (!usesInputImages) {
    return {
      perImage: positiveOrNull(cost0),
      perInputImage: null,
      tiers: [],
    }
  }

  const thresholds = collectInputImageThresholds(expr)
  const maxThreshold = thresholds.reduce((max, value) => Math.max(max, value), 0)
  const probeMax = Math.min(
    INPUT_IMAGE_PROBE_CAP,
    Math.max(4, maxThreshold + 1)
  )
  const costs: Array<number | null> = []
  for (let count = 0; count <= probeMax; count++) {
    costs.push(imageCostAt(expr, resolution, count))
  }

  const finiteCosts = costs.filter((cost): cost is number => cost != null)
  if (finiteCosts.length === 0) {
    return { perImage: null, perInputImage: null, tiers: [] }
  }

  if (finiteCosts.every((cost) => nearlyEqual(cost, finiteCosts[0]))) {
    return {
      perImage: positiveOrNull(finiteCosts[0]),
      perInputImage: null,
      tiers: [],
    }
  }

  const firstCost = costs[0]
  const secondCost = costs[1]
  if (firstCost != null && secondCost != null) {
    const delta = secondCost - firstCost
    if (delta > PRICE_EPSILON) {
      let linear = true
      for (let count = 2; count <= probeMax; count++) {
        const cost = costs[count]
        if (cost == null || !nearlyEqual(cost, firstCost + count * delta)) {
          linear = false
          break
        }
      }
      if (linear) {
        return {
          perImage: positiveOrNull(firstCost),
          perInputImage: positiveOrNull(delta),
          tiers: [],
        }
      }
    }
  }

  let start = 0
  if (
    thresholds.length > 0 &&
    costs[0] != null &&
    costs[1] != null &&
    nearlyEqual(costs[0], costs[1])
  ) {
    start = 1
  }

  const tiers: ImageInputTier[] = []
  let index = start
  while (index <= probeMax) {
    const price = costs[index]
    if (price == null || price <= PRICE_EPSILON) {
      index++
      continue
    }
    let end = index
    while (
      end < probeMax &&
      costs[end + 1] != null &&
      nearlyEqual(costs[end + 1] as number, price)
    ) {
      end++
    }
    let label: string
    if (end === probeMax) {
      label = `${index}+`
    } else if (index === end) {
      label = String(index)
    } else {
      label = `${index}-${end}`
    }
    tiers.push({ label, perImage: price })
    index = end + 1
  }

  if (tiers.length <= 1) {
    return {
      perImage: positiveOrNull(tiers[0]?.perImage ?? cost0),
      perInputImage: null,
      tiers: [],
    }
  }

  return {
    perImage: null,
    perInputImage: null,
    tiers,
  }
}

function emptyTaskPriceRow(resolution: string | null): TaskPriceRow {
  return {
    resolution,
    inputPerSecond: null,
    outputPerSecond: null,
    perSecond: null,
    perImage: null,
    perInputImage: null,
    inputImages: null,
  }
}

function isTaskExprModel(model: PricingModel): boolean {
  return model.billing_mode === 'tiered_expr' && Boolean(model.billing_expr)
}

export function getTaskBillingExpr(model: PricingModel): string {
  if (!isTaskExprModel(model)) return ''
  const { billingExpr } = splitBillingExprAndRequestRules(
    model.billing_expr || ''
  )
  return stripExprVersion(billingExpr)
}

export function isTaskPricingModel(model: PricingModel): boolean {
  const expr = getTaskBillingExpr(model)
  if (!expr) return false
  return usesTaskUsageVars(expr) || exprUsesTaskVars(expr)
}

export function getTaskPricingModeLabelKey(
  summary: TaskPricingSummary | null | undefined
): string | null {
  if (!summary) return null
  if (summary.usesSeconds) return 'Per-second billing'
  if (summary.usesImages) return 'Per-image billing'
  return null
}

export function getModelBillingModeLabelKey(model: PricingModel): string {
  const taskLabel = getTaskPricingModeLabelKey(getTaskPricingSummary(model))
  if (taskLabel) return taskLabel
  if (model.billing_mode === 'tiered_expr' && Boolean(model.billing_expr)) {
    return 'Dynamic Pricing'
  }
  if (isTokenBasedModel(model)) return 'Token-based'
  return 'Per Request'
}

export function getTaskPricingSummary(
  model: PricingModel,
  options: TaskPriceOptions = {}
): TaskPricingSummary | null {
  const expr = getTaskBillingExpr(model)
  if (!expr) return null
  if (!usesTaskUsageVars(expr) && !exprUsesTaskVars(expr)) return null

  const tokenTiers = parseTiersFromExpr(expr)
  const hasTokenPrices = tokenTiers.some((tier) =>
    Object.entries(tier).some(
      ([field, value]) =>
        field.endsWith('Price') && Number(value) > 0
    )
  )
  if (hasTokenPrices && usesChatTokenVars(expr)) return null

  const usesResolution = /\bresolution\b/.test(expr)
  const usesSplitDuration = exprUsesSplitDurationVars(expr)
  const usesSeconds =
    usesSplitDuration || /\b(seconds|duration)\b/.test(expr)
  const usesImages = /\b(image_count|input_image_count)\b/.test(expr)
  const probes = resolveResolutionProbes(expr, usesImages)

  const rows: TaskPriceRow[] = []
  for (const probe of probes) {
    let inputPerSecond: number | null = null
    let outputPerSecond: number | null = null
    let perSecond: number | null = null

    if (usesSplitDuration) {
      inputPerSecond = positiveOrNull(
        evalTaskCost(
          expr,
          usageForResolution(probe.value, {
            seconds: 1,
            duration: 1,
            inputSeconds: 1,
            outputSeconds: 0,
          })
        )
      )
      outputPerSecond = positiveOrNull(
        evalTaskCost(
          expr,
          usageForResolution(probe.value, {
            seconds: 1,
            duration: 1,
            inputSeconds: 0,
            outputSeconds: 1,
          })
        )
      )
      if (
        inputPerSecond != null &&
        outputPerSecond != null &&
        nearlyEqual(inputPerSecond, outputPerSecond)
      ) {
        perSecond = outputPerSecond
      }
    } else if (usesSeconds) {
      perSecond = positiveOrNull(
        evalTaskCost(
          expr,
          usageForResolution(probe.value, {
            seconds: 1,
            duration: 1,
            inputSeconds: 0,
            outputSeconds: 1,
          })
        )
      )
      outputPerSecond = perSecond
    }

    const imagePricing = usesImages
      ? analyzeImageInputPricing(expr, probe.value)
      : { perImage: null, perInputImage: null, tiers: [] }

    const baseRow: TaskPriceRow = {
      ...emptyTaskPriceRow(probe.label),
      inputPerSecond: applyDisplayAdjustments(inputPerSecond, options),
      outputPerSecond: applyDisplayAdjustments(outputPerSecond, options),
      perSecond: applyDisplayAdjustments(perSecond, options),
    }

    if (imagePricing.tiers.length > 0) {
      for (const tier of imagePricing.tiers) {
        const perImage = applyDisplayAdjustments(tier.perImage, options)
        if (
          baseRow.inputPerSecond == null &&
          baseRow.outputPerSecond == null &&
          baseRow.perSecond == null &&
          perImage == null
        ) {
          continue
        }
        rows.push({
          ...baseRow,
          perImage,
          inputImages: tier.label,
        })
      }
      continue
    }

    const perImage = applyDisplayAdjustments(imagePricing.perImage, options)
    const perInputImage = applyDisplayAdjustments(
      imagePricing.perInputImage,
      options
    )
    if (
      baseRow.inputPerSecond == null &&
      baseRow.outputPerSecond == null &&
      baseRow.perSecond == null &&
      perImage == null &&
      perInputImage == null
    ) {
      continue
    }

    rows.push({
      ...baseRow,
      perImage,
      perInputImage,
    })
  }

  if (rows.length === 0) return null

  const splitInputOutput = rows.some(
    (row) =>
      row.inputPerSecond != null &&
      row.outputPerSecond != null &&
      !nearlyEqual(row.inputPerSecond, row.outputPerSecond)
  )

  return {
    rows,
    usesResolution,
    usesSeconds,
    usesSplitDuration,
    usesImages,
    usesInputImageTiers: rows.some((row) => Boolean(row.inputImages)),
    usesInputImageSurcharge: rows.some((row) => row.perInputImage != null),
    splitInputOutput,
  }
}
