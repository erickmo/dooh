// The price of screens, as GET /admin/billing gives it. From from_screens paid screens up, each one costs price_per_month.
export type PriceTier = { from_screens: number; price_per_month: number }

// What each paid screen costs a month when there are n of them; 0 when no price is set.
export function priceFor(tiers: PriceTier[], n: number): number {
  return tiers.filter((p) => p.from_screens <= Math.max(1, n)).at(-1)?.price_per_month ?? 0
}
