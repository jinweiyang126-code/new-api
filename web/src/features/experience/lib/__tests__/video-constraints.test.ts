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
import assert from 'node:assert/strict'
import { describe, test } from 'node:test'

import {
  coerceVideoDuration,
  getVideoDurationsForModel,
  isNoiseUpstreamMessage,
  isVideoDurationAllowed,
  sanitizeVideoFailureMessage,
} from '../video-constraints'

describe('video-constraints', () => {
  test('kling only allows 5 and 10 seconds', () => {
    assert.deepEqual(getVideoDurationsForModel('kling-2.5-turbo-video'), [
      '5',
      '10',
    ])
    assert.equal(isVideoDurationAllowed('kling-2.5-turbo-video', '4'), false)
    assert.equal(isVideoDurationAllowed('kling-2.5-turbo-video', '5'), true)
  })

  test('coerce snaps invalid kling duration to 5', () => {
    assert.equal(coerceVideoDuration('kling-2.5-turbo-video', '4'), '5')
    assert.equal(coerceVideoDuration('kling-2.5-turbo-video', '10'), '10')
  })

  test('seedance keeps 4s when selected', () => {
    assert.equal(coerceVideoDuration('seedance-2.0', '4'), '4')
    assert.ok(getVideoDurationsForModel('seedance-2.0').includes('4'))
  })

  test('sanitize drops success envelope and clarifies duration errors', () => {
    assert.equal(isNoiseUpstreamMessage('success'), true)
    assert.equal(
      sanitizeVideoFailureMessage('success', 'Generation failed'),
      'Generation failed'
    )
    const clarified = sanitizeVideoFailureMessage(
      "task failed with status: FAIL, message: create gen_video task, failed. ret:1201,msg:duration value '4' is invalid",
      'Generation failed'
    )
    assert.match(clarified, /Duration 4s is not supported/)
  })
})
