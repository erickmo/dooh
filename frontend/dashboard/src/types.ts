// Shapes returned by the admin API (contract v3). Secrets are never returned.

// A station group: its layout and timing (screens inherit them when they turn on group settings), and its promo slides.
export type Group = {
  id: number
  name: string
  template: string
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  station_count: number
  content_count: number
  created_at: string
  updated_at: string
}

export type Station = {
  id: number
  name: string
  template: string
  width: number
  height: number
  group_id: number
  group_name: string
  use_group_settings: boolean
  // the screen's own layout and timing, kept while it uses group settings
  own_settings: { template: string; slide_seconds: number; refresh_seconds: number; items_per_page: number }
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  station_key: string
  screen_path: string
  content_count: number
  created_at: string
  updated_at: string
}

export type Template = {
  id: string
  name: string
  station_count: number
}

// One promo slide. It belongs to a station group and shows on every screen in that group.
export type Content = {
  id: number
  group_id: number
  name: string
  promo_title: string
  price: number
  old_price: number
  currency: string
  promo_start: string | null
  promo_end: string | null
  discount_percent: number
  created_at: string
  updated_at: string
}

export type ApiToken = {
  id: number
  name: string
  created_at: string
  last_used_at: string | null
}

// The reply to creating a token. token is shown once and never again.
export type CreatedApiToken = {
  id: number
  name: string
  token: string
  created_at: string
}
