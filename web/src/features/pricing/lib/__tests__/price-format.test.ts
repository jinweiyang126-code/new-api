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
import { describe, expect, it } from 'vitest'

import { QUOTA_TYPE_VALUES } from '../../constants'
import type { PricingModel } from '../../types'
import { formatFixedPrice, formatRequestPrice } from '../price'

function requestModel(price: number): PricingModel {
  return {
    id: 1,
    model_name: 'request-model',
    quota_type: QUOTA_TYPE_VALUES.REQUEST,
    model_ratio: 0,
    completion_ratio: 0,
    model_price: price,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
  }
}

describe('plaza request price display', () => {
  it('keeps five-decimal listing prices instead of rounding to four digits', () => {
    expect(formatRequestPrice(requestModel(0.01248))).toBe('$0.01248')
    expect(formatRequestPrice(requestModel(0.01536))).toBe('$0.01536')
    expect(formatRequestPrice(requestModel(0.00126))).toBe('$0.00126')
  })

  it('keeps the same billed precision in group request prices', () => {
    expect(
      formatFixedPrice(requestModel(0.01248), 'default', false, 1, 1, {
        default: 1,
      })
    ).toBe('$0.01248')
  })

  it('still strips trailing zeros for shorter request prices', () => {
    expect(formatRequestPrice(requestModel(0.0192))).toBe('$0.0192')
    expect(formatRequestPrice(requestModel(0.072))).toBe('$0.072')
  })
})
