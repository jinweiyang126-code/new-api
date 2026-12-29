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

/** Fallback durations when the model family is unknown. Avoids 4s (invalid for Kling). */
export const DEFAULT_VIDEO_DURATIONS = [
  '5',
  '6',
  '8',
  '10',
  '12',
  '15',
] as const

export const DEFAULT_VIDEO_DURATION = '5'

type RangeDurationRule = {
  kind: 'range'
  /** Case-insensitive substring match against the model id. */
  match: string
  min: number
  max: number
  defaultDuration: number
}

type EnumDurationRule = {
  kind: 'enum'
  /** Case-insensitive substring match against the model id. */
  match: string
  durations: readonly number[]
  defaultDuration: number
}

type DurationRule = RangeDurationRule | EnumDurationRule

export type VideoDurationSliderSpec = {
  min: number
  max: number
  defaultSeconds: number
  /** When set, the slider snaps to these discrete seconds. */
  allowedSeconds: number[] | null
}

/**
 * First matching rule wins. Keep more specific prefixes before generic ones.
 * Range models accept every integer second in [min, max]; enum models only
 * accept the listed values.
 */
const DURATION_RULES: readonly DurationRule[] = [
  {
    kind: 'enum',
    match: 'berry0.2',
    durations: [1, 5, 8],
    defaultDuration: 5,
  },
  // Before generic "berry" — "blueberry" contains "berry" as a substring.
  {
    kind: 'range',
    match: 'blueberry',
    min: 3,
    max: 15,
    defaultDuration: 5,
  },
  // Before generic "berry" — "redberry" contains "berry" as a substring.
  {
    kind: 'range',
    match: 'redberry',
    min: 2,
    max: 15,
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'strawberry',
    min: 2,
    max: 45,
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'berry1.0',
    min: 2,
    max: 30,
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'berry0.7',
    min: 2,
    max: 15,
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'berry0.6',
    min: 2,
    max: 15,
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'berry0.5',
    durations: [5, 10],
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'berry',
    durations: [5, 8],
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'wan3.0-video',
    min: 2,
    max: 30,
    defaultDuration: 5,
  },
  {
    kind: 'range',
    match: 'video_happywan',
    min: 2,
    max: 45,
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'kling',
    durations: [5, 10],
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'seedance',
    durations: [4, 5, 8, 12],
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'hailuo',
    durations: [6, 10],
    defaultDuration: 6,
  },
  {
    kind: 'enum',
    match: 'minimax',
    durations: [6, 10],
    defaultDuration: 6,
  },
  {
    kind: 'enum',
    match: 'runway',
    durations: [5, 10],
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'luma',
    durations: [5, 9],
    defaultDuration: 5,
  },
  {
    kind: 'enum',
    match: 'sora',
    durations: [4, 8, 12],
    defaultDuration: 4,
  },
]

const DEFAULT_DURATION_RULE: EnumDurationRule = {
  kind: 'enum',
  match: '',
  durations: DEFAULT_VIDEO_DURATIONS.map((value) => Number(value)),
  defaultDuration: Number(DEFAULT_VIDEO_DURATION),
}

export type ExperienceVideoMode = 't2v' | 'i2v-first-frame'

/**
 * Models that need a first-frame / reference image and are not pure text-to-video.
 * Matched case-insensitively against the model id.
 */
const IMAGE_REQUIRED_MARKERS = [
  'i2v',
  'blueberry',
  'img2video',
  'image2video',
  'image-to-video',
] as const

/**
 * Models that need a video (or reference video) input — not suited to the
 * experience center's text-only or first-frame-image UX.
 */
const VIDEO_INPUT_REQUIRED_MARKERS = [
  'videoedit',
  'r2v',
  'flashvsr',
  'w_animate',
] as const

/**
 * Non-video SKUs that may still be tagged openai-video in pricing metadata
 * (image edit / face swap / chat / prompt-gen). Hide from Video experience.
 */
const NON_VIDEO_EXPERIENCE_MARKERS = [
  'faces_swap',
  'head_swap',
  '_image',
  '-image',
  'image_edit',
  'image-edit',
  'pro_prompt',
  'deepseek',
  'papaya',
  'quenepa3.8',
  'quenepa_plus',
  'zimage',
] as const

function includesAnyMarker(lower: string, markers: readonly string[]): boolean {
  return markers.some((marker) => lower.includes(marker))
}

/** True when the catalog model expects an image / first-frame input. */
export function isVideoModelImageRequired(modelName: string): boolean {
  const lower = (modelName ?? '').trim().toLowerCase()
  if (!lower) return false
  return includesAnyMarker(lower, IMAGE_REQUIRED_MARKERS)
}

/** True when the catalog model expects video / reference-video input. */
export function isVideoModelVideoInputRequired(modelName: string): boolean {
  const lower = (modelName ?? '').trim().toLowerCase()
  if (!lower) return false
  return includesAnyMarker(lower, VIDEO_INPUT_REQUIRED_MARKERS)
}

/** True when the model is not a video-generation SKU for the experience UI. */
export function isNonVideoExperienceModel(modelName: string): boolean {
  const lower = (modelName ?? '').trim().toLowerCase()
  if (!lower) return false
  return includesAnyMarker(lower, NON_VIDEO_EXPERIENCE_MARKERS)
}

/**
 * Whether a model should appear in the experience center for the given mode.
 * - Always hide non-video / video-input-only SKUs
 * - t2v: also hide image-required SKUs
 */
export function isVideoModelAllowedForMode(
  modelName: string,
  mode: ExperienceVideoMode
): boolean {
  if (!modelName) return false
  if (isNonVideoExperienceModel(modelName)) return false
  if (isVideoModelVideoInputRequired(modelName)) return false
  if (mode === 't2v' && isVideoModelImageRequired(modelName)) return false
  return true
}

export function filterVideoModelsForMode<T extends { model_name: string }>(
  models: T[],
  mode: ExperienceVideoMode
): T[] {
  return models.filter((m) => isVideoModelAllowedForMode(m.model_name, mode))
}

function findDurationRule(modelName: string): DurationRule {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return DEFAULT_DURATION_RULE
  for (const rule of DURATION_RULES) {
    if (lower.includes(rule.match)) return rule
  }
  return DEFAULT_DURATION_RULE
}

function listSecondsForRule(rule: DurationRule): number[] {
  if (rule.kind === 'enum') return [...rule.durations]
  const seconds: number[] = []
  for (let value = rule.min; value <= rule.max; value += 1) {
    seconds.push(value)
  }
  return seconds
}

function nearestAllowedSeconds(
  allowed: readonly number[],
  seconds: number
): number {
  let best = allowed[0] ?? Number(DEFAULT_VIDEO_DURATION)
  let bestDistance = Math.abs(seconds - best)
  for (const value of allowed) {
    const distance = Math.abs(seconds - value)
    if (distance < bestDistance) {
      best = value
      bestDistance = distance
    }
  }
  return best
}

function parseDurationSeconds(duration: string): number | null {
  const parsed = Number.parseInt(duration, 10)
  if (!Number.isFinite(parsed)) return null
  return parsed
}

export function getVideoDurationSliderSpec(
  modelName: string
): VideoDurationSliderSpec {
  const rule = findDurationRule(modelName)
  if (rule.kind === 'range') {
    return {
      min: rule.min,
      max: rule.max,
      defaultSeconds: rule.defaultDuration,
      allowedSeconds: null,
    }
  }
  const allowedSeconds = [...rule.durations]
  return {
    min: allowedSeconds[0] ?? Number(DEFAULT_VIDEO_DURATION),
    max: allowedSeconds.at(-1) ?? Number(DEFAULT_VIDEO_DURATION),
    defaultSeconds: rule.defaultDuration,
    allowedSeconds,
  }
}

export function getVideoDurationsForModel(modelName: string): string[] {
  return listSecondsForRule(findDurationRule(modelName)).map(String)
}

export function getDefaultVideoDuration(modelName: string): string {
  return String(findDurationRule(modelName).defaultDuration)
}

/** Snap seconds onto the model's legal range or nearest allowed enum value. */
export function snapVideoDurationSeconds(
  modelName: string,
  seconds: number
): number {
  const rule = findDurationRule(modelName)
  if (!Number.isFinite(seconds)) return rule.defaultDuration
  if (rule.kind === 'range') {
    if (seconds < rule.min) return rule.min
    if (seconds > rule.max) return rule.max
    return Math.round(seconds)
  }
  if (rule.durations.includes(seconds)) return seconds
  return nearestAllowedSeconds(rule.durations, seconds)
}

/** Keep current duration when still allowed; otherwise snap to a legal value. */
export function coerceVideoDuration(
  modelName: string,
  currentDuration: string
): string {
  const parsed = parseDurationSeconds(currentDuration)
  if (parsed == null) return getDefaultVideoDuration(modelName)
  return String(snapVideoDurationSeconds(modelName, parsed))
}

export function isVideoDurationAllowed(
  modelName: string,
  duration: string
): boolean {
  const parsed = parseDurationSeconds(duration)
  if (parsed == null) return false
  return snapVideoDurationSeconds(modelName, parsed) === parsed
}

/** Short label for the legal duration window, e.g. `2-30s` or `5s, 10s`. */
export function getVideoDurationSupportLabel(modelName: string): string {
  const spec = getVideoDurationSliderSpec(modelName)
  if (!spec.allowedSeconds) return `${spec.min}-${spec.max}s`
  return spec.allowedSeconds.map((value) => `${value}s`).join(', ')
}

/**
 * Experience clarity options. Values are lowercase ids used by the UI / size map;
 * MioRouter payloads use uppercase (1080P / 2K / 4K) via the relay adaptor.
 *
 * Source: MioRouter partner getPartnerApiPrice videoPricing.sr.
 */
export const DEFAULT_VIDEO_RESOLUTIONS = ['480p', '720p', '1080p'] as const

type ResolutionRule = {
  match: string
  resolutions: readonly string[]
  defaultResolution: string
}

const RESOLUTION_RULES: readonly ResolutionRule[] = [
  // More specific Berry1.0 SKUs before the generic "berry1.0" rule.
  {
    match: 'berry1.0_fhd',
    resolutions: ['2k', '4k'],
    defaultResolution: '2k',
  },
  {
    match: 'berry1.0_hd',
    resolutions: ['1080p', '2k', '4k'],
    defaultResolution: '1080p',
  },
  {
    match: 'berry1.0_sd',
    resolutions: ['720p', '1080p', '2k', '4k'],
    defaultResolution: '720p',
  },
  {
    match: 'berry1.0',
    resolutions: ['480p', '720p', '1080p'],
    defaultResolution: '720p',
  },
  {
    match: 'berry0.7_i2v',
    resolutions: ['720p', '1080p'],
    defaultResolution: '1080p',
  },
  {
    match: 'berry0.6_i2v',
    resolutions: ['720p', '1080p'],
    defaultResolution: '720p',
  },
  {
    match: 'berry0.5_i2v',
    resolutions: ['480p', '720p', '1080p'],
    defaultResolution: '720p',
  },
  {
    match: 'video_happywan_prime',
    resolutions: ['480p', '720p', '1080p', '4k'],
    defaultResolution: '720p',
  },
  {
    match: 'video_happywan',
    resolutions: ['480p', '720p', '1080p'],
    defaultResolution: '720p',
  },
]

/** Prime Qoder models can request HDR; the base video_happywan model cannot. */
export function isVideoModelHDRSupported(modelName: string): boolean {
  return (modelName ?? '').trim().toLowerCase().includes('video_happywan_prime')
}

export function getVideoResolutionsForModel(modelName: string): string[] {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return [...DEFAULT_VIDEO_RESOLUTIONS]
  for (const rule of RESOLUTION_RULES) {
    if (lower.includes(rule.match)) {
      return [...rule.resolutions]
    }
  }
  return [...DEFAULT_VIDEO_RESOLUTIONS]
}

export function getDefaultVideoResolution(modelName: string): string {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return '720p'
  for (const rule of RESOLUTION_RULES) {
    if (lower.includes(rule.match)) {
      return rule.defaultResolution
    }
  }
  return '720p'
}

/** Keep current resolution when still allowed; otherwise snap to the model default. */
export function coerceVideoResolution(
  modelName: string,
  currentResolution: string
): string {
  const allowed = getVideoResolutionsForModel(modelName)
  if (allowed.includes(currentResolution)) return currentResolution
  const preferred = getDefaultVideoResolution(modelName)
  return allowed.includes(preferred) ? preferred : (allowed[0] ?? '720p')
}

/** Envelope chatter that must not be shown as the failure reason. */
const NOISE_MESSAGES = new Set([
  'success',
  'ok',
  'okay',
  'done',
  'completed',
  'succeed',
  'succeeded',
])

export function isNoiseUpstreamMessage(
  message: string | undefined | null
): boolean {
  if (!message) return true
  return NOISE_MESSAGES.has(message.trim().toLowerCase())
}

/**
 * Prefer a human-readable failure string; drop shell messages like "success".
 * Recognizes common duration rejection text from Kling-style upstreams.
 */
export function sanitizeVideoFailureMessage(
  raw: string | undefined | null,
  fallback: string
): string {
  const text = (raw ?? '').trim()
  if (!text || isNoiseUpstreamMessage(text)) return fallback

  const durationMatch = text.match(
    /duration\s+value\s+'?(\d+)'?\s+is\s+invalid/i
  )
  if (durationMatch) {
    return `Duration ${durationMatch[1]}s is not supported for this model. ${text}`
  }

  return text
}
