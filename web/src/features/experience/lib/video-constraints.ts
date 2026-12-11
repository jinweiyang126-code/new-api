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
export const DEFAULT_VIDEO_DURATIONS = ['5', '6', '8', '10', '12', '15'] as const

export const DEFAULT_VIDEO_DURATION = '5'

type DurationRule = {
  /** Case-insensitive substring match against the model id. */
  match: string
  durations: readonly string[]
  defaultDuration: string
}

/**
 * First matching rule wins. Keep more specific prefixes before generic ones.
 * Values mirror common BasicRouter / vendor limits; extend as upstream docs change.
 */
const DURATION_RULES: readonly DurationRule[] = [
  {
    match: 'kling',
    durations: ['5', '10'],
    defaultDuration: '5',
  },
  {
    match: 'seedance',
    durations: ['4', '5', '8', '12'],
    defaultDuration: '5',
  },
  {
    match: 'hailuo',
    durations: ['6', '10'],
    defaultDuration: '6',
  },
  {
    match: 'minimax',
    durations: ['6', '10'],
    defaultDuration: '6',
  },
  {
    match: 'runway',
    durations: ['5', '10'],
    defaultDuration: '5',
  },
  {
    match: 'luma',
    durations: ['5', '9'],
    defaultDuration: '5',
  },
  {
    match: 'sora',
    durations: ['4', '8', '12'],
    defaultDuration: '4',
  },
]

export function getVideoDurationsForModel(modelName: string): string[] {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return [...DEFAULT_VIDEO_DURATIONS]
  for (const rule of DURATION_RULES) {
    if (lower.includes(rule.match)) {
      return [...rule.durations]
    }
  }
  return [...DEFAULT_VIDEO_DURATIONS]
}

export function getDefaultVideoDuration(modelName: string): string {
  const lower = modelName.trim().toLowerCase()
  if (!lower) return DEFAULT_VIDEO_DURATION
  for (const rule of DURATION_RULES) {
    if (lower.includes(rule.match)) {
      return rule.defaultDuration
    }
  }
  return DEFAULT_VIDEO_DURATION
}

/** Keep current duration when still allowed; otherwise snap to the model default. */
export function coerceVideoDuration(
  modelName: string,
  currentDuration: string
): string {
  const allowed = getVideoDurationsForModel(modelName)
  if (allowed.includes(currentDuration)) return currentDuration
  const preferred = getDefaultVideoDuration(modelName)
  return allowed.includes(preferred) ? preferred : (allowed[0] ?? DEFAULT_VIDEO_DURATION)
}

export function isVideoDurationAllowed(
  modelName: string,
  duration: string
): boolean {
  return getVideoDurationsForModel(modelName).includes(duration)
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

export function isNoiseUpstreamMessage(message: string | undefined | null): boolean {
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
