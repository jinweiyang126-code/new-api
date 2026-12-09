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

export type SupportedParameter = {
  name: string
  type:
    | 'number'
    | 'integer'
    | 'boolean'
    | 'string'
    | 'object'
    | 'array'
    | 'enum'
  defaultValue?: string | number | boolean
  range?: string
  enumValues?: string[]
  descriptionKey: string
  required?: boolean
}

export type SupportedParametersSource = 'model' | 'endpoint'

export type SupportedParametersResult = {
  source: SupportedParametersSource
  /** Endpoint type used for the protocol baseline when source is endpoint. */
  endpointType?: string
  params: SupportedParameter[]
}

const OPENAI_CHAT_PARAMS: SupportedParameter[] = [
  {
    name: 'messages',
    type: 'array',
    required: true,
    descriptionKey: 'Conversation messages (role + content)',
  },
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Model id to call',
  },
  {
    name: 'temperature',
    type: 'number',
    defaultValue: 1,
    range: '0 ~ 2',
    descriptionKey: 'Sampling temperature; lower is more deterministic',
  },
  {
    name: 'top_p',
    type: 'number',
    defaultValue: 1,
    range: '0 ~ 1',
    descriptionKey: 'Nucleus sampling probability mass',
  },
  {
    name: 'max_tokens',
    type: 'integer',
    range: '>= 1',
    descriptionKey: 'Maximum number of tokens in the response',
  },
  {
    name: 'stream',
    type: 'boolean',
    defaultValue: false,
    descriptionKey: 'Stream tokens via Server-Sent Events',
  },
  {
    name: 'stop',
    type: 'array',
    descriptionKey: 'Up to 4 strings that stop generation',
  },
  {
    name: 'tools',
    type: 'array',
    descriptionKey: 'Tool / function declarations the model may call',
  },
  {
    name: 'tool_choice',
    type: 'string',
    enumValues: ['auto', 'none', 'required'],
    descriptionKey: 'Tool-choice policy or specific tool name',
  },
  {
    name: 'response_format',
    type: 'object',
    descriptionKey: 'Force JSON object or schema-conforming output',
  },
  {
    name: 'user',
    type: 'string',
    descriptionKey: 'End-user identifier for abuse monitoring',
  },
]

const OPENAI_RESPONSE_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Model id to call',
  },
  {
    name: 'input',
    type: 'string',
    required: true,
    descriptionKey: 'Text or item list input for the Responses API',
  },
  {
    name: 'instructions',
    type: 'string',
    descriptionKey: 'System-style instructions for the response',
  },
  {
    name: 'max_output_tokens',
    type: 'integer',
    range: '>= 1',
    descriptionKey: 'Maximum number of output tokens',
  },
  {
    name: 'stream',
    type: 'boolean',
    defaultValue: false,
    descriptionKey: 'Stream events via Server-Sent Events',
  },
  {
    name: 'tools',
    type: 'array',
    descriptionKey: 'Tool / function declarations the model may call',
  },
  {
    name: 'temperature',
    type: 'number',
    defaultValue: 1,
    range: '0 ~ 2',
    descriptionKey: 'Sampling temperature; lower is more deterministic',
  },
]

const ANTHROPIC_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Model id to call',
  },
  {
    name: 'messages',
    type: 'array',
    required: true,
    descriptionKey: 'Conversation messages (role + content)',
  },
  {
    name: 'max_tokens',
    type: 'integer',
    required: true,
    range: '>= 1',
    descriptionKey: 'Maximum number of tokens in the response',
  },
  {
    name: 'system',
    type: 'string',
    descriptionKey: 'System prompt',
  },
  {
    name: 'temperature',
    type: 'number',
    range: '0 ~ 1',
    descriptionKey: 'Sampling temperature; lower is more deterministic',
  },
  {
    name: 'top_p',
    type: 'number',
    range: '0 ~ 1',
    descriptionKey: 'Nucleus sampling probability mass',
  },
  {
    name: 'stream',
    type: 'boolean',
    defaultValue: false,
    descriptionKey: 'Stream tokens via Server-Sent Events',
  },
  {
    name: 'tools',
    type: 'array',
    descriptionKey: 'Tool / function declarations the model may call',
  },
  {
    name: 'tool_choice',
    type: 'object',
    descriptionKey: 'Tool-choice policy object',
  },
]

const GEMINI_PARAMS: SupportedParameter[] = [
  {
    name: 'contents',
    type: 'array',
    required: true,
    descriptionKey: 'Gemini content turns (role + parts)',
  },
  {
    name: 'generationConfig',
    type: 'object',
    descriptionKey: 'temperature, topP, maxOutputTokens, and related options',
  },
  {
    name: 'systemInstruction',
    type: 'object',
    descriptionKey: 'System instruction parts',
  },
  {
    name: 'tools',
    type: 'array',
    descriptionKey: 'Tool / function declarations the model may call',
  },
  {
    name: 'safetySettings',
    type: 'array',
    descriptionKey: 'Per-category safety thresholds',
  },
]

const EMBEDDING_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Embedding model id',
  },
  {
    name: 'input',
    type: 'string',
    required: true,
    descriptionKey: 'Text or array of texts to embed',
  },
  {
    name: 'dimensions',
    type: 'integer',
    range: '>= 1',
    descriptionKey: 'Truncate embeddings to this many dimensions',
  },
  {
    name: 'encoding_format',
    type: 'enum',
    enumValues: ['float', 'base64'],
    defaultValue: 'float',
    descriptionKey: 'Wire encoding for the embedding vectors',
  },
  {
    name: 'user',
    type: 'string',
    descriptionKey: 'End-user identifier for abuse monitoring',
  },
]

const IMAGE_GENERATION_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Image model id',
  },
  {
    name: 'prompt',
    type: 'string',
    required: true,
    descriptionKey: 'Text description of the desired image',
  },
  {
    name: 'size',
    type: 'enum',
    enumValues: ['256x256', '512x512', '1024x1024', '1024x1792', '1792x1024'],
    defaultValue: '1024x1024',
    descriptionKey: 'Output image size',
  },
  {
    name: 'quality',
    type: 'enum',
    enumValues: ['standard', 'hd'],
    defaultValue: 'standard',
    descriptionKey: 'Generation quality preset',
  },
  {
    name: 'n',
    type: 'integer',
    defaultValue: 1,
    range: '1 ~ 10',
    descriptionKey: 'Number of images to generate',
  },
  {
    name: 'response_format',
    type: 'enum',
    enumValues: ['url', 'b64_json'],
    defaultValue: 'url',
    descriptionKey: 'How to deliver the resulting image',
  },
]

const OPENAI_VIDEO_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Video model id',
  },
  {
    name: 'prompt',
    type: 'string',
    required: true,
    descriptionKey: 'Text description of the desired video',
  },
  {
    name: 'seconds',
    type: 'integer',
    range: '>= 1',
    descriptionKey: 'Requested video duration in seconds (OpenAI Videos API)',
  },
  {
    name: 'size',
    type: 'string',
    descriptionKey: 'Output size / resolution when the model supports it',
  },
  {
    name: 'input_reference',
    type: 'string',
    descriptionKey: 'Optional reference image for image-to-video models',
  },
]

const JINA_RERANK_PARAMS: SupportedParameter[] = [
  {
    name: 'model',
    type: 'string',
    required: true,
    descriptionKey: 'Rerank model id',
  },
  {
    name: 'query',
    type: 'string',
    required: true,
    descriptionKey: 'Query to rank documents against',
  },
  {
    name: 'documents',
    type: 'array',
    required: true,
    descriptionKey: 'Candidate documents to rerank',
  },
  {
    name: 'top_n',
    type: 'integer',
    range: '>= 1',
    descriptionKey: 'Return only the top N ranked documents',
  },
]

const ENDPOINT_BASELINES: Record<string, SupportedParameter[]> = {
  openai: OPENAI_CHAT_PARAMS,
  'openai-response': OPENAI_RESPONSE_PARAMS,
  'openai-response-compact': OPENAI_RESPONSE_PARAMS,
  'openai-alpha-search': OPENAI_RESPONSE_PARAMS,
  anthropic: ANTHROPIC_PARAMS,
  gemini: GEMINI_PARAMS,
  embeddings: EMBEDDING_PARAMS,
  'image-generation': IMAGE_GENERATION_PARAMS,
  'openai-video': OPENAI_VIDEO_PARAMS,
  'jina-rerank': JINA_RERANK_PARAMS,
}

const ENDPOINT_PRIORITY = [
  'openai-video',
  'image-generation',
  'embeddings',
  'jina-rerank',
  'anthropic',
  'gemini',
  'openai-response',
  'openai-response-compact',
  'openai-alpha-search',
  'openai',
] as const

function isSupportedParameter(value: unknown): value is SupportedParameter {
  if (!value || typeof value !== 'object') return false
  const row = value as Record<string, unknown>
  return typeof row.name === 'string' && row.name.length > 0
}

function normalizeParameter(value: SupportedParameter): SupportedParameter {
  return {
    name: value.name,
    type: value.type ?? 'string',
    defaultValue: value.defaultValue,
    range: value.range,
    enumValues: Array.isArray(value.enumValues) ? value.enumValues : undefined,
    descriptionKey:
      typeof value.descriptionKey === 'string' && value.descriptionKey
        ? value.descriptionKey
        : value.name,
    required: Boolean(value.required),
  }
}

function parseModelOverride(
  raw: PricingModel['supported_parameters']
): SupportedParameter[] | null {
  if (!Array.isArray(raw) || raw.length === 0) return null
  const parsed = raw.filter(isSupportedParameter).map(normalizeParameter)
  return parsed.length > 0 ? parsed : null
}

/** Prefer generation endpoints when a model advertises several types. */
export function pickPrimaryEndpointType(
  endpointTypes: string[] | undefined,
  preferred?: string
): string | undefined {
  if (preferred && endpointTypes?.includes(preferred)) return preferred
  if (!endpointTypes || endpointTypes.length === 0) return undefined
  for (const type of ENDPOINT_PRIORITY) {
    if (endpointTypes.includes(type)) return type
  }
  return endpointTypes[0]
}

export function getEndpointParameterBaseline(
  endpointType: string | undefined
): SupportedParameter[] {
  if (!endpointType) return []
  return ENDPOINT_BASELINES[endpointType] ?? []
}

/**
 * Resolve request parameters for the model square API tab.
 * Model catalog overrides win; otherwise use the OpenAI-compatible protocol
 * baseline for the selected / primary endpoint type.
 */
export function resolveSupportedParameters(
  model: PricingModel,
  preferredEndpointType?: string
): SupportedParametersResult {
  const override = parseModelOverride(model.supported_parameters)
  if (override) {
    return { source: 'model', params: override }
  }

  const endpointType = pickPrimaryEndpointType(
    model.supported_endpoint_types,
    preferredEndpointType
  )
  return {
    source: 'endpoint',
    endpointType,
    params: getEndpointParameterBaseline(endpointType),
  }
}
