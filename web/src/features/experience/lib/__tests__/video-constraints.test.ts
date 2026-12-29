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
  coerceVideoResolution,
  getDefaultVideoDuration,
  getVideoDurationSliderSpec,
  getVideoDurationsForModel,
  getVideoResolutionsForModel,
  isNoiseUpstreamMessage,
  isVideoDurationAllowed,
  isVideoModelAllowedForMode,
  isVideoModelHDRSupported,
  isVideoModelImageRequired,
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

  test('coerce snaps invalid kling duration to the nearest allowed value', () => {
    assert.equal(coerceVideoDuration('kling-2.5-turbo-video', '4'), '5')
    assert.equal(coerceVideoDuration('kling-2.5-turbo-video', '8'), '10')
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

  test('Blueberry accepts every integer second from 3 to 15', () => {
    assert.equal(getVideoDurationSliderSpec('mtree/Blueberry1.1').min, 3)
    assert.equal(getVideoDurationSliderSpec('mtree/Blueberry1.1').max, 15)
    assert.equal(isVideoDurationAllowed('mtree/Blueberry1.1', '7'), true)
    assert.equal(coerceVideoDuration('mtree/Blueberry1.1', '10'), '10')
    assert.equal(coerceVideoDuration('mtree/Blueberry1.1', '20'), '15')
  })

  test('Berry1.0 accepts integer seconds from 2 to 30', () => {
    assert.equal(getVideoDurationSliderSpec('mtree/Berry1.0_HD').min, 2)
    assert.equal(getVideoDurationSliderSpec('mtree/Berry1.0_HD').max, 30)
    assert.equal(isVideoDurationAllowed('mtree/Berry1.0_HD', '18'), true)
    assert.equal(isVideoDurationAllowed('mtree/Berry1.0_HD', '8'), true)
    assert.equal(coerceVideoDuration('mtree/Berry1.0', '1'), '2')
    assert.equal(coerceVideoDuration('mtree/Berry1.0', '31'), '30')
    assert.equal(getDefaultVideoDuration('mtree/Berry1.0'), '5')
  })

  test('Berry0.5 still only allows 5 and 10 seconds', () => {
    assert.deepEqual(getVideoDurationsForModel('mtree/Berry0.5_i2v_preview'), [
      '5',
      '10',
    ])
    assert.equal(coerceVideoDuration('mtree/Berry0.5_i2v_preview', '8'), '10')
  })

  test('wan3.0-video uses the same 2-30s range as Berry1.0', () => {
    assert.equal(getVideoDurationSliderSpec('wan3.0-video').min, 2)
    assert.equal(getVideoDurationSliderSpec('wan3.0-video-prime').max, 30)
    assert.equal(isVideoDurationAllowed('wan3.0-video', '20'), true)
  })

  test('Redberry is not trapped by the generic berry duration rule', () => {
    assert.equal(getVideoDurationSliderSpec('mtree/Redberry1.0').min, 2)
    assert.equal(getVideoDurationSliderSpec('mtree/Redberry1.0').max, 15)
    assert.equal(isVideoDurationAllowed('mtree/Redberry1.0', '7'), true)
    assert.equal(coerceVideoDuration('mtree/Redberry1.0', '20'), '15')
  })

  test('Berry1.0 HD/FHD resolution options follow Mio videoPricing.sr', () => {
    assert.deepEqual(getVideoResolutionsForModel('mtree/Berry1.0_HD'), [
      '1080p',
      '2k',
      '4k',
    ])
    assert.deepEqual(getVideoResolutionsForModel('mtree/Berry1.0_FHD_Turbo'), [
      '2k',
      '4k',
    ])
    assert.equal(coerceVideoResolution('mtree/Berry1.0_HD', '720p'), '1080p')
    assert.equal(coerceVideoResolution('mtree/Berry1.0_FHD', '1080p'), '2k')
    assert.equal(coerceVideoResolution('mtree/Berry1.0_FHD', '4k'), '4k')
  })

  test('t2v mode hides i2v / media-required models', () => {
    assert.equal(isVideoModelImageRequired('mtree/Berry0.2_i2v_lora'), true)
    assert.equal(
      isVideoModelAllowedForMode('mtree/Berry0.2_i2v_lora', 't2v'),
      false
    )
    assert.equal(
      isVideoModelAllowedForMode('mtree/Berry0.2_i2v_lora', 'i2v-first-frame'),
      true
    )
    assert.equal(isVideoModelAllowedForMode('mtree/Berry1.0', 't2v'), true)
    assert.equal(isVideoModelAllowedForMode('mtree/Flashvsr', 't2v'), false)
    assert.equal(
      isVideoModelAllowedForMode('mtree/Flashvsr', 'i2v-first-frame'),
      false
    )
    assert.equal(isVideoModelAllowedForMode('mtree/Faces_swap', 't2v'), false)
    assert.equal(
      isVideoModelAllowedForMode('mtree/deepseek_v4.1_flash', 't2v'),
      false
    )
    assert.equal(
      isVideoModelAllowedForMode('mtree/Berry0.7_image', 'i2v-first-frame'),
      false
    )
  })

  test('Qoder video_happywan uses 2-45s and Prime adds 4K plus HDR', () => {
    assert.equal(getVideoDurationSliderSpec('video_happywan').min, 2)
    assert.equal(getVideoDurationSliderSpec('video_happywan').max, 45)
    assert.equal(getVideoDurationSliderSpec('video_happywan_prime').max, 45)
    assert.deepEqual(getVideoResolutionsForModel('video_happywan'), [
      '480p',
      '720p',
      '1080p',
    ])
    assert.deepEqual(getVideoResolutionsForModel('video_happywan_prime'), [
      '480p',
      '720p',
      '1080p',
      '4k',
    ])
    assert.equal(isVideoModelHDRSupported('video_happywan'), false)
    assert.equal(isVideoModelHDRSupported('video_happywan_prime'), true)
    assert.equal(coerceVideoResolution('video_happywan', '4k'), '720p')
    assert.equal(coerceVideoResolution('video_happywan_prime', '4k'), '4k')
  })
})
