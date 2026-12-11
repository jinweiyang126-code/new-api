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

import type { LogOtherData } from '../../types'
import { getTieredBillingSummary, isTaskExprBillingLog } from '../format'

describe('task expr billing log display helpers', () => {
  test('detects task expr logs', () => {
    assert.equal(isTaskExprBillingLog({ is_task: true }), true)
    assert.equal(isTaskExprBillingLog({ task_expr_mode: true }), true)
    assert.equal(
      isTaskExprBillingLog({
        billing_mode: 'tiered_expr',
        model_price: 0,
      }),
      false
    )
  })

  test('skips chat tier summary for task logs so UI uses settled model_price', () => {
    const other: LogOtherData = {
      is_task: true,
      task_expr_mode: true,
      billing_mode: 'tiered_expr',
      model_price: 0.5,
      matched_tier: 'happywan',
      expr_b64: Buffer.from(
        'tier("happywan", (input_seconds + output_seconds) * (resolution == "720p" ? 0.1 : 0.05))',
        'utf8'
      ).toString('base64'),
    }
    assert.equal(getTieredBillingSummary(other), null)
  })
})
