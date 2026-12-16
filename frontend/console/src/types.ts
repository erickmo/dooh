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
}

// The web address clients sign in at. Empty when none is saved.
export type DashboardAddress = {
  address: string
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
