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
  CHANNEL_TYPE_OPTIONS,
  CHANNEL_TYPE_QODER,
  CHANNEL_TYPE_WARNINGS,
  MODEL_FETCHABLE_TYPES,
  QODER_VIDEO_MODELS,
} from '../../constants'
import { getChannelTypeConfig } from '../channel-type-config'
import { getChannelTypeIcon, getKeyPromptForType } from '../channel-utils'
import { getModelCategory } from '../model-categories'

describe('Qoder channel', () => {
  test('registers type 64 with torch models, fetch, icon, and warning', () => {
    const option = CHANNEL_TYPE_OPTIONS.find(
      (item) => item.value === CHANNEL_TYPE_QODER
    )
    assert.deepEqual(option, { value: CHANNEL_TYPE_QODER, label: 'Qoder' })
    assert.equal(MODEL_FETCHABLE_TYPES.has(CHANNEL_TYPE_QODER), true)
    assert.equal(getChannelTypeIcon(CHANNEL_TYPE_QODER), 'Qoder')
    assert.equal(
      getKeyPromptForType(CHANNEL_TYPE_QODER),
      'Qoder Service Account Key'
    )
    assert.equal(getChannelTypeConfig(CHANNEL_TYPE_QODER).icon, 'qoder')
    assert.equal(
      getChannelTypeConfig(CHANNEL_TYPE_QODER).defaultBaseUrl,
      'https://api.qoder.com/api/v1/torch'
    )
    assert.match(
      CHANNEL_TYPE_WARNINGS[CHANNEL_TYPE_QODER],
      /api\.qoder\.com\/api\/v1\/torch/
    )
    assert.deepEqual(
      [...QODER_VIDEO_MODELS],
      ['video_happywan', 'video_happywan_prime']
    )
    assert.equal(getModelCategory('video_happywan'), 'Qoder')
    assert.equal(getModelCategory('video_happywan_prime'), 'Qoder')
  })
})
