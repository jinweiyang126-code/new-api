import { describe, expect, it } from 'vitest'

import {
  evalExprLocally,
  type ExtraTokenValues,
} from '../../../pricing/lib/tier-expr'

import { mergeMioRouterPricingImport } from '../miorouter-pricing-import'
import {
  parseCsvLine,
  parsePricingCsv,
  pricingMapsToCsv,
} from '../pricing-csv'

const EMPTY_EXTRAS: ExtraTokenValues = {
  cacheReadTokens: 0,
  cacheCreateTokens: 0,
  cacheCreate1hTokens: 0,
  imageTokens: 0,
  imageOutputTokens: 0,
  audioInputTokens: 0,
  audioOutputTokens: 0,
}

const HAPPYWAN_EXPR =
  'tier("happywan", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.2 : (resolution == "720p" ? 0.1 : 0.05)))'

const PRIME_EXPR =
  'tier("happywan-prime", input_seconds * (resolution == "1080p" ? 0.168 : (resolution == "720p" ? 0.084 : 0.0408)) + output_seconds * (resolution == "1080p" ? 0.28 : (resolution == "720p" ? 0.14 : 0.068)))'

describe('parseCsvLine', () => {
  it('parses plain and quoted fields with escaped quotes', () => {
    expect(parseCsvLine('a,b,c')).toEqual(['a', 'b', 'c'])
    expect(parseCsvLine('"a,b",c')).toEqual(['a,b', 'c'])
    expect(parseCsvLine('"say ""hi""",x')).toEqual(['say "hi"', 'x'])
  })
})

describe('pricingMapsToCsv / parsePricingCsv', () => {
  it('round-trips happywan expressions that contain commas and quotes', () => {
    const csv = pricingMapsToCsv({
      modelPrice: { happywan: 0, 'happywan-prime': 0 },
      billingMode: {
        happywan: 'tiered_expr',
        'happywan-prime': 'tiered_expr',
      },
      billingExpr: {
        happywan: HAPPYWAN_EXPR,
        'happywan-prime': PRIME_EXPR,
      },
      notes: {
        happywan: 'I/O same rate',
      },
    })

    expect(csv.startsWith('model,model_price,')).toBe(true)
    expect(csv).toContain('""1080p""')

    const draft = parsePricingCsv(csv)
    expect(draft.model_price?.happywan).toBe(0)
    expect(draft.billing_mode?.happywan).toBe('tiered_expr')
    expect(draft.billing_expr?.happywan).toBe(HAPPYWAN_EXPR)
    expect(draft.billing_expr?.['happywan-prime']).toBe(PRIME_EXPR)
    expect(draft.notes?.happywan).toBe('I/O same rate')
  })

  it('omits empty cells so merge does not clear existing values', () => {
    const draft = parsePricingCsv(
      [
        'model,model_price,model_ratio,completion_ratio,billing_mode,billing_expr,notes',
        'foo,,,,"tiered_expr","tier(""foo"", seconds * 0.1)",',
      ].join('\n')
    )
    expect(draft.model_price).toBeUndefined()
    expect(draft.model_ratio).toBeUndefined()
    expect(draft.billing_mode?.foo).toBe('tiered_expr')
    expect(draft.billing_expr?.foo).toBe('tier("foo", seconds * 0.1)')

    const merged = mergeMioRouterPricingImport(
      draft,
      {
        modelPriceJson: JSON.stringify({ foo: 1.5 }),
        billingModeJson: JSON.stringify({ foo: 'fixed' }),
        billingExprJson: JSON.stringify({ foo: 'old' }),
      },
      { overwrite: true }
    )
    expect(merged.modelPrice.foo).toBe(1.5)
    expect(merged.billingMode.foo).toBe('tiered_expr')
    expect(merged.billingExpr.foo).toBe('tier("foo", seconds * 0.1)')
  })

  it('respects overwrite=false when merging CSV draft', () => {
    const draft = parsePricingCsv(
      [
        'model,model_price,model_ratio,completion_ratio,billing_mode,billing_expr,notes',
        'bar,0,,,tiered_expr,"seconds * 0.2",',
      ].join('\n')
    )
    const merged = mergeMioRouterPricingImport(
      draft,
      {
        modelPriceJson: JSON.stringify({ bar: 9 }),
        billingExprJson: JSON.stringify({ bar: 'keep-me' }),
      },
      { overwrite: false }
    )
    expect(merged.modelPrice.bar).toBe(9)
    expect(merged.billingExpr.bar).toBe('keep-me')
    expect(merged.applied.modelPrice).not.toContain('bar')
  })

  it('rejects CSV without model header', () => {
    expect(() =>
      parsePricingCsv('name,model_price\nx,1\n')
    ).toThrow(/model/i)
  })

  it('keeps estimator working after export → import round-trip', () => {
    const csv = pricingMapsToCsv({
      modelPrice: { happywan: 0 },
      billingMode: { happywan: 'tiered_expr' },
      billingExpr: { happywan: HAPPYWAN_EXPR },
    })
    const draft = parsePricingCsv(csv)
    const merged = mergeMioRouterPricingImport(
      draft,
      {
        modelPriceJson: '{}',
        billingModeJson: '{}',
        billingExprJson: '{}',
      },
      { overwrite: true }
    )
    const expr = merged.billingExpr.happywan
    const result = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, {
      seconds: 5,
      inputSeconds: 0,
      outputSeconds: 5,
      resolution: '480p',
    })
    expect(result.error).toBeNull()
    expect(result.cost).toBeCloseTo(0.25, 6)
  })
})
