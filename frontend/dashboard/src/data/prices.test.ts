import { expect, it } from 'vitest'
import { priceFor } from './prices'

it('takes the price of the highest step the count reaches', () => {
  const tiers = [{ from_screens: 1, price_per_month: 75000 }, { from_screens: 5, price_per_month: 60000 }]
  expect([0, 1, 4, 5, 90].map((n) => priceFor(tiers, n))).toEqual([75000, 75000, 75000, 60000, 60000])
  expect(priceFor([], 3)).toBe(0)
})
