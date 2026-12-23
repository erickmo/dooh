// A client of the service, as the developer console shows it.
export type Client = {
  id: number
  name: string
  email: string // the client's sign-in email, "" when it has none yet
  active: boolean
  group_count: number
  screen_count: number
  created_at: string
  updated_at: string
  time_zone: string // an IANA zone name, for example Asia/Jakarta: the zone the client's dashboard and "today" use
}

// The web address clients sign in at. Empty when none is saved.
export type DashboardAddress = {
  address: string
}

// Promo slide counts for one client, by their dates. newest_at is null when the client has no promos.
export type PromoSummary = {
  total: number
  running: number
  ended: number
  starting_soon: number
  newest_at: string | null
}

// A screen group of a client, with how many screens it has.
export type ClientGroup = {
  id: number
  name: string
  screen_count: number
}

// An API token of a client. The token value is never sent to the console, only its name and dates.
export type ClientToken = {
  id: number
  name: string
  created_at: string
  last_used_at: string | null
}

// The Space that stores promo pictures. The secret key is never sent back; only whether one is saved.
export type StorageSettings = {
  endpoint: string
  region: string
  bucket: string
  access_key: string
  secret_saved: boolean
  configured: boolean
}

// How many screens a self-signed client may have.
export type FreeScreens = {
  free_screens: number
}

// The mail server for sign-up confirm emails. The password is never sent back, only whether one is saved.
export type MailSettings = {
  host: string
  port: number
  username: string
  from: string
  password_saved: boolean
  configured: boolean
}

// Online payment through Midtrans. The keys are never sent back, only whether each one is saved.
export type PaymentSettings = {
  mode: 'off' | 'sandbox' | 'production'
  sandbox_key_saved: boolean
  production_key_saved: boolean
  from_server_file: boolean // nothing saved here yet; the server's own settings file decides
}

// One client in the reports. What each number means is written in backend/api/internal/store/reports.go.
export type ClientReport = {
  id: number
  name: string
  email: string
  active: boolean
  self_signed: boolean
  source: string
  created_at: string
  verified: boolean
  last_login_at: string | null
  billed: boolean
  balance: number
  screens: number
  free_limit: number
  free_screens: number
  billable_screens: number
  paid_screens: number
  off: number
  next_end: string | null
  monthly_spend: number
  cash_in: number
  seen_24h: number
  seen_7d: number
  last_seen_at: string | null
  contents: number
  last_content_at: string | null
  bought: boolean
  storage_bytes: number
}

export type DayStats = {
  day: string
  clients: number
  live_clients: number
  paying_clients: number
  screens: number
  paid_screens: number
  seen_screens: number
  run_rate: number
  wallet_owed: number
}

export type Money = {
  month: string
  opening: number
  cash_online: number
  cash_hand: number
  gifts: number
  screens: number
  storage: number
  refunds: number
  closing: number
}

export type Summary = { now: DayStats; week_ago: DayStats | null; new_week: number; month: Money; last_month: Money; calls: number }
export type MoneyReport = { months: Money[]; balanced: boolean; entries_total: number; wallets_total: number }

export type Call = { client_id: number; name: string; email: string; reason: string; detail: string; last_note: string }

export type Steps = { month: string; joined: number; verified: number; content: number; screen: number; seen: number; topped_up: number; bought: number }
export type SourceCount = { source: string; joined: number; seen: number; bought: number }
export type StepsReport = { total: Steps; months: Steps[]; sources: SourceCount[] }

export type PaymentRow = {
  id: number
  client_id: number
  client: string
  order_id: string
  amount: number
  months: number
  pack_qty: number
  status: 'pending' | 'paid' | 'done' | 'failed' | 'review'
  test: boolean
  problem: boolean
  note: string
  created_at: string
  paid_at: string | null
}
export type PaymentsReport = { opened: number; paid: number; paid_amount: number; unfinished: number; review: number; orders: PaymentRow[] }
