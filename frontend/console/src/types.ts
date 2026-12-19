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
