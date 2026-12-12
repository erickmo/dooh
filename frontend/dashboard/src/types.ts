// Shapes returned by the admin API (contract version 1). Secrets are never returned.

export type Station = {
  id: number
  name: string
  design: string
  width: number
  height: number
  connection_id: number
  connection_name: string | null
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  station_key: string
  screen_path: string
  created_at: string
  updated_at: string
}

export type Connection = {
  id: number
  name: string
  type: string
  base_url: string
  price_list: string | null
  company: string | null
  has_key: boolean
  created_at: string
  updated_at: string
}

export type Design = {
  id: string
  name: string
  station_count: number
}

export type TestResult = { ok: boolean; promo_count: number }
