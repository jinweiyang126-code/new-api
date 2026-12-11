import { describe, expect, it } from 'vitest'

import {
  isVisualPlaceholderExpr,
  resolveTieredEditorBootstrap,
} from '../tier-expr'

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
