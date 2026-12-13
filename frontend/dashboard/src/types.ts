// Shapes returned by the admin API (contract v3). Secrets are never returned.

export type Group = {
  id: number
  name: string
  station_count: number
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

// One promo slide. Read only in this dashboard: contents are added through the API.
export type Content = {
  id: number
  station_id: number
  name: string
  promo_title: string
  price: number
  old_price: number
  currency: string
  promo_start: string | null
  promo_end: string | null
  discount_percent: number
  picture: string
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
