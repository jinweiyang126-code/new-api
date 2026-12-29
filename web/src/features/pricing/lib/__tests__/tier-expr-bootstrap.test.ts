import { describe, expect, it } from 'vitest'

import {
  evalExprLocally,
  exprUsesSplitDurationVars,
  exprUsesTaskVars,
  isVisualPlaceholderExpr,
  resolveTieredEditorBootstrap,
  type ExtraTokenValues,
} from '../tier-expr'

const EMPTY_EXTRAS: ExtraTokenValues = {
  cacheReadTokens: 0,
  cacheCreateTokens: 0,
  cacheCreate1hTokens: 0,
  imageTokens: 0,
  imageOutputTokens: 0,
  audioInputTokens: 0,
  audioOutputTokens: 0,
}

describe('resolveTieredEditorBootstrap', () => {
  it('opens chat p/c expressions in visual mode', () => {
    const boot = resolveTieredEditorBootstrap('tier("base", p * 3 + c * 15)')
    expect(boot.mode).toBe('visual')
    expect(boot.visualConfig?.tiers[0]?.input_unit_cost).toBe(3)
  })

  it('opens happywan-style task expressions in raw mode', () => {
    const expr =
      'tier("happywan", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.2 : (resolution == "720p" ? 0.1 : 0.05)))'
    const boot = resolveTieredEditorBootstrap(expr)
    expect(boot.mode).toBe('raw')
    expect(boot.visualConfig).toBeNull()
  })

  it('opens empty expressions with the visual default (new model)', () => {
    const boot = resolveTieredEditorBootstrap('')
    expect(boot.mode).toBe('visual')
    expect(boot.visualConfig?.tiers).toHaveLength(1)
  })
})

describe('isVisualPlaceholderExpr', () => {
  it('detects the empty visual defaults that must not clobber task pricing', () => {
    expect(isVisualPlaceholderExpr('p * 0 + c * 0')).toBe(true)
    expect(isVisualPlaceholderExpr('tier("base", p * 0 + c * 0)')).toBe(true)
    expect(
      isVisualPlaceholderExpr(
        'tier("happywan", (input_seconds + output_seconds) * 0.1)'
      )
    ).toBe(false)
  })
})

describe('evalExprLocally task vars', () => {
  it('defines input_seconds/output_seconds for happywan-style preview', () => {
    const expr =
      'tier("happywan", (input_seconds + output_seconds) * (resolution == "1080p" ? 0.2 : (resolution == "720p" ? 0.1 : 0.05)))'
    expect(exprUsesTaskVars(expr)).toBe(true)
    expect(exprUsesSplitDurationVars(expr)).toBe(true)

    const result = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, {
      seconds: 5,
      duration: 5,
      inputSeconds: 0,
      outputSeconds: 5,
      resolution: '480p',
    })
    expect(result.error).toBeNull()
    expect(result.matchedTier).toBe('happywan')
    expect(result.cost).toBeCloseTo(0.25, 6)
  })

  it('evaluates hdr as a task billing variable', () => {
    const expr = 'tier("qoder-prime", seconds * (hdr == 1 ? 0.2 : 0.1))'
    expect(exprUsesTaskVars(expr)).toBe(true)
    const sdr = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, {
      seconds: 5,
      hdr: 0,
    })
    const hdr = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, {
      seconds: 5,
      hdr: 1,
    })
    expect(sdr.error).toBeNull()
    expect(hdr.error).toBeNull()
    expect(sdr.cost).toBeCloseTo(0.5, 6)
    expect(hdr.cost).toBeCloseTo(1.0, 6)
  })

  it('evaluates happywan-prime split input/output rates', () => {
    const expr =
      'tier("happywan-prime", input_seconds * (resolution == "1080p" ? 0.168 : (resolution == "720p" ? 0.084 : 0.0408)) + output_seconds * (resolution == "1080p" ? 0.28 : (resolution == "720p" ? 0.14 : 0.068)))'
    const result = evalExprLocally(expr, 0, 0, EMPTY_EXTRAS, {
      seconds: 5,
      inputSeconds: 0,
      outputSeconds: 5,
      resolution: '480p',
    })
    expect(result.error).toBeNull()
    expect(result.cost).toBeCloseTo(0.34, 6)
  })

  it('defaults missing input_seconds to 0 and output_seconds to seconds', () => {
    const result = evalExprLocally(
      'input_seconds * 0.1 + output_seconds * 0.2',
      0,
      0,
      EMPTY_EXTRAS,
      { seconds: 5, resolution: '720p' }
    )
    expect(result.error).toBeNull()
    expect(result.cost).toBeCloseTo(1.0, 6)
  })
})
