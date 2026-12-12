// A client of the service, as the developer console shows it.
export type Client = {
  id: number
  name: string
  email: string // the client's sign-in email, "" when it has none yet
  active: boolean
  connection_count: number
  screen_count: number
  created_at: string
  updated_at: string
}
