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
import { useTranslation } from 'react-i18next'

import { Label } from '@/components/ui/label'
import { Slider } from '@/components/ui/slider'

import {
  getVideoDurationSliderSpec,
  getVideoDurationSupportLabel,
  snapVideoDurationSeconds,
} from '../lib/video-constraints'

type VideoDurationSliderProps = {
  model: string
  duration: string
  disabled?: boolean
  onDurationChange: (duration: string) => void
}

function readSliderSeconds(nextValue: number | readonly number[]): number {
  if (typeof nextValue === 'number') return nextValue
  return nextValue[0] ?? 0
}

/** Drag-to-select clip length, snapped to the current model's legal seconds. */
export function VideoDurationSlider(props: VideoDurationSliderProps) {
  const { t } = useTranslation()
  const spec = getVideoDurationSliderSpec(props.model)
  const seconds = snapVideoDurationSeconds(
    props.model,
    Number.parseInt(props.duration, 10)
  )
  const allowedSeconds = spec.allowedSeconds
  const sliderMin = allowedSeconds ? 0 : spec.min
  const sliderMax = allowedSeconds
    ? Math.max(allowedSeconds.length - 1, 0)
    : spec.max
  const sliderValue = allowedSeconds
    ? Math.max(allowedSeconds.indexOf(seconds), 0)
    : seconds

  return (
    <div className='grid gap-2'>
      <div className='flex items-center justify-between gap-3'>
        <Label htmlFor='experience-video-duration'>{t('Clip duration')}</Label>
        <span className='text-sm font-medium tabular-nums'>{seconds}s</span>
      </div>
      <Slider
        id='experience-video-duration'
        className='py-1.5'
        disabled={props.disabled || !props.model}
        min={sliderMin}
        max={sliderMax}
        step={1}
        value={[sliderValue]}
        aria-label={t('Clip duration')}
        aria-valuetext={`${seconds}s`}
        onValueChange={(nextValue) => {
          const raw = readSliderSeconds(nextValue)
          if (allowedSeconds) {
            const nextSeconds = allowedSeconds[raw] ?? spec.defaultSeconds
            props.onDurationChange(String(nextSeconds))
            return
          }
          props.onDurationChange(
            String(snapVideoDurationSeconds(props.model, raw))
          )
        }}
      />
      <div className='text-muted-foreground flex items-center justify-between text-xs'>
        <span>{spec.min}s</span>
        <span>
          {t('Supports {{range}}', {
            range: getVideoDurationSupportLabel(props.model),
          })}
        </span>
        <span>{spec.max}s</span>
      </div>
    </div>
  )
}
