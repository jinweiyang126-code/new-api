import { describe, expect, it } from 'vitest'

import type { PricingModel } from '../../types'
import {
  pickPrimaryEndpointType,
  resolveSupportedParameters,
} from '../supported-parameters'

function model(partial: Partial<PricingModel>): PricingModel {
  return {
    id: 1,
    model_name: 'demo',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    ...partial,
  }
}

describe('resolveSupportedParameters', () => {
  it('prefers catalog overrides over endpoint baselines', () => {
    const result = resolveSupportedParameters(
      model({
        supported_endpoint_types: ['openai'],
        supported_parameters: [
          {
            name: 'first_frame',
            type: 'string',
            required: true,
            descriptionKey: 'Reference image',
          },
        ],
      })
    )
    expect(result.source).toBe('model')
    expect(result.params.map((p) => p.name)).toEqual(['first_frame'])
  })

  it('uses openai-video baseline for video endpoints', () => {
    const result = resolveSupportedParameters(
      model({ supported_endpoint_types: ['openai', 'openai-video'] }),
      'openai-video'
    )
    expect(result.source).toBe('endpoint')
    expect(result.endpointType).toBe('openai-video')
    expect(result.params.some((p) => p.name === 'prompt')).toBe(true)
    expect(result.params.some((p) => p.name === 'temperature')).toBe(false)
  })

  it('returns empty when no endpoints and no override', () => {
    const result = resolveSupportedParameters(model({}))
    expect(result.params).toEqual([])
  })
})

describe('pickPrimaryEndpointType', () => {
  it('prefers generation endpoints', () => {
    expect(
      pickPrimaryEndpointType(['openai', 'openai-video', 'embeddings'])
    ).toBe('openai-video')
  })
})
