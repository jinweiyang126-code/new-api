import { describe, expect, it } from 'vitest'

import type { PricingModel } from '../../types'
import {
  getModelBillingModeLabelKey,
  getTaskPricingSummary,
  isTaskPricingModel,
} from '../task-price'

const HAPPYWAN_EXPR =
  'tier("happywan", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.17 : (resolution == "720p" ? 0.085 : (resolution == "480p" ? 0.0425 : 0.0425))))'

const HAPPYWAN_PRIME_EXPR =
  'tier("happywan-prime", input_seconds * (resolution == "1080p" ? 0.1596 : (resolution == "720p" ? 0.0798 : (resolution == "480p" ? 0.03876 : 0.03876))) + output_seconds * (resolution == "1080p" ? 0.266 : (resolution == "720p" ? 0.133 : (resolution == "480p" ? 0.0646 : 0.0646))))'

function taskModel(
  name: string,
  expr: string
): PricingModel {
  return {
    id: 1,
    model_name: name,
    quota_type: 0,
    model_ratio: 0,
    completion_ratio: 0,
    enable_groups: ['default'],
    billing_mode: 'tiered_expr',
    billing_expr: expr,
  }
}

describe('getTaskPricingSummary', () => {
  it('reads imported happywan customer prices by resolution', () => {
    const summary = getTaskPricingSummary(taskModel('happywan', HAPPYWAN_EXPR))
    expect(summary).not.toBeNull()
    expect(isTaskPricingModel(taskModel('happywan', HAPPYWAN_EXPR))).toBe(true)
    expect(summary?.splitInputOutput).toBe(false)
    expect(summary?.rows.map((row) => row.resolution)).toEqual([
      '480p',
      '720p',
      '1080p',
    ])
    expect(summary?.rows[0]?.perSecond).toBeCloseTo(0.0425, 6)
    expect(summary?.rows[1]?.perSecond).toBeCloseTo(0.085, 6)
    expect(summary?.rows[2]?.perSecond).toBeCloseTo(0.17, 6)
  })

  it('reads imported happywan-prime split input/output customer prices', () => {
    const summary = getTaskPricingSummary(
      taskModel('happywan-prime', HAPPYWAN_PRIME_EXPR)
    )
    expect(summary?.splitInputOutput).toBe(true)
    expect(summary?.rows[0]?.inputPerSecond).toBeCloseTo(0.03876, 6)
    expect(summary?.rows[0]?.outputPerSecond).toBeCloseTo(0.0646, 6)
    expect(summary?.rows[1]?.inputPerSecond).toBeCloseTo(0.0798, 6)
    expect(summary?.rows[1]?.outputPerSecond).toBeCloseTo(0.133, 6)
    expect(summary?.rows[2]?.inputPerSecond).toBeCloseTo(0.1596, 6)
    expect(summary?.rows[2]?.outputPerSecond).toBeCloseTo(0.266, 6)
  })

  it('applies group ratio without converting through token units', () => {
    const summary = getTaskPricingSummary(taskModel('happywan', HAPPYWAN_EXPR), {
      groupRatioMultiplier: 2,
    })
    expect(summary?.rows[0]?.perSecond).toBeCloseTo(0.085, 6)
  })

  it('labels the unmatched fallback branch when 480p is omitted from equalities', () => {
    const expr =
      'tier("happywan", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.17 : (resolution == "720p" ? 0.085 : 0.0425)))'
    const summary = getTaskPricingSummary(taskModel('happywan', expr))
    expect(summary?.rows.map((row) => row.resolution)).toEqual([
      '480p',
      '720p',
      '1080p',
    ])
    expect(summary?.rows[0]?.perSecond).toBeCloseTo(0.0425, 6)
  })

  it('does not treat token-tier expressions as task pricing', () => {
    const model = taskModel('chat', 'tier("base", p * 3 + c * 15)')
    expect(isTaskPricingModel(model)).toBe(false)
    expect(getTaskPricingSummary(model)).toBeNull()
    expect(getModelBillingModeLabelKey(model)).toBe('Dynamic Pricing')
  })

  it('labels per-second task models separately from token dynamic pricing', () => {
    expect(
      getModelBillingModeLabelKey(taskModel('happywan', HAPPYWAN_EXPR))
    ).toBe('Per-second billing')
    expect(
      getModelBillingModeLabelKey(taskModel('happywan-prime', HAPPYWAN_PRIME_EXPR))
    ).toBe('Per-second billing')
  })

  it('labels image-count task models as per-image billing', () => {
    expect(
      getModelBillingModeLabelKey(taskModel('image-task', 'image_count * 0.02'))
    ).toBe('Per-image billing')
  })

  it('keeps a single per-image price when input images are unused', () => {
    const summary = getTaskPricingSummary(
      taskModel('image-task', 'image_count * 0.02')
    )
    expect(summary?.rows).toHaveLength(1)
    expect(summary?.rows[0]?.perImage).toBeCloseTo(0.02, 6)
    expect(summary?.rows[0]?.inputImages).toBeNull()
    expect(summary?.usesInputImageTiers).toBe(false)
  })

  it('lists edit-model prices for each billed input-image count', () => {
    const summary = getTaskPricingSummary(
      taskModel(
        'mtree/Quenepa_image_edit_pro',
        'tier("Quenepa_image_edit_pro", image_count * (input_image_count >= 3 ? 0.04416 : (input_image_count >= 2 ? 0.04128 : 0.0384)))'
      )
    )
    expect(summary?.usesInputImageTiers).toBe(true)
    expect(summary?.rows.map((row) => row.inputImages)).toEqual(['1', '2', '3+'])
    expect(summary?.rows[0]?.perImage).toBeCloseTo(0.0384, 6)
    expect(summary?.rows[1]?.perImage).toBeCloseTo(0.04128, 6)
    expect(summary?.rows[2]?.perImage).toBeCloseTo(0.04416, 6)
  })

  it('lists edit2.1 input-image tiers instead of only the starting price', () => {
    const summary = getTaskPricingSummary(
      taskModel(
        'mtree/Quenepa_image_edit2.1_pro',
        'tier("Quenepa_image_edit2.1_pro", image_count * (input_image_count >= 3 ? 0.05376 : (input_image_count >= 2 ? 0.05088 : 0.048)))'
      )
    )
    expect(summary?.rows.map((row) => row.inputImages)).toEqual(['1', '2', '3+'])
    expect(summary?.rows[0]?.perImage).toBeCloseTo(0.048, 6)
    expect(summary?.rows[1]?.perImage).toBeCloseTo(0.05088, 6)
    expect(summary?.rows[2]?.perImage).toBeCloseTo(0.05376, 6)
  })

  it('shows output and input image unit prices for additive image billing', () => {
    const summary = getTaskPricingSummary(
      taskModel(
        'mtree/Quenepa_image_3.0',
        'tier("Quenepa_image_3.0", image_count * 0.0288 + input_image_count * 0.00288)'
      )
    )
    expect(summary?.rows).toHaveLength(1)
    expect(summary?.rows[0]?.perImage).toBeCloseTo(0.0288, 6)
    expect(summary?.rows[0]?.perInputImage).toBeCloseTo(0.00288, 6)
    expect(summary?.usesInputImageSurcharge).toBe(true)
  })

  it('shows 1k fallback, 2k, and input-image surcharge for image 3.0 pro', () => {
    const summary = getTaskPricingSummary(
      taskModel(
        'mtree/Quenepa_image_3.0_pro',
        'tier("Quenepa_image_3.0_pro", image_count * (resolution == "2k" ? 0.072 : 0.0384) + input_image_count * 0.00288)'
      )
    )
    expect(summary?.usesResolution).toBe(true)
    expect(summary?.rows.map((row) => row.resolution)).toEqual(['1k', '2k'])
    expect(summary?.rows[0]?.perImage).toBeCloseTo(0.0384, 6)
    expect(summary?.rows[1]?.perImage).toBeCloseTo(0.072, 6)
    expect(summary?.rows[0]?.perInputImage).toBeCloseTo(0.00288, 6)
    expect(summary?.rows[1]?.perInputImage).toBeCloseTo(0.00288, 6)
  })
})
