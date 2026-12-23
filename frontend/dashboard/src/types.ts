// Shapes returned by the admin API (contract v3). Secrets are never returned.

// A screen group: its layout and timing (screens inherit them when they turn on group settings), its branding
// (logo, footer news, color), the sections of a look with sections, and its promo slides.
export type Group = {
  id: number
  name: string
  template: string
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  news: string
  color: string
  background_color: string
  footer_text_color: string
  logo_side: string
  logo: boolean
  split_left: number
  split_right: number
  split_third: number
  qr_enabled: boolean
  qr_url: string
  event: string
  youtube_sound: boolean // promos' YouTube videos play with sound on every screen of the group
  screen_count: number
  content_count: number
  created_at: string
  updated_at: string
}

// A part of a screen group, for one kind of promo (for example product promos or membership invitations).
export type Section = {
  id: number
  group_id: number
  name: string
  content_count: number
  created_at: string
  updated_at: string
}

export type Screen = {
  id: number
  name: string
  template: string
  width: number
  height: number
  group_id: number
  group_name: string
  // the one section the screen shows; 0 shows every section of the group
  shown_section_id: number
  use_group_settings: boolean
  // the screen's own layout and timing, kept while it uses group settings
  own_settings: { template: string; slide_seconds: number; refresh_seconds: number; items_per_page: number }
  slide_seconds: number
  refresh_seconds: number
  items_per_page: number
  screen_key: string
  screen_path: string
  content_count: number
  // how the screen connects: online, offline, never (no connection yet) or off (turned off)
  connection: 'online' | 'offline' | 'never' | 'off'
  // the last time the screen connected; null before its first connection
  last_seen_at: string | null
  created_at: string
  updated_at: string
}

export type Template = {
  id: string
  name: string
  screen_count: number
  sections: number
}

export type ContentKind = 'promo' | 'banner'
export type TimeZone = 'Asia/Jakarta' | 'Asia/Makassar' | 'Asia/Jayapura'
export type BannerFormat = 'full' | 'half' | 'strip'
export type BannerPosition = 'top' | 'bottom' | 'left' | 'right' | 'center'

// One slide: a product promo or a banner. It belongs to a screen group and shows on every screen in that group.
// kind is set when it is made and never changes. Fields of the other kind come back empty ("", 0, null or false).
export type Content = {
  id: number
  group_id: number
  kind: ContentKind
  // the section the promo is in; 0 when it is in no section
  section_id: number
  name: string
  promo_title: string
  price: number
  old_price: number
  currency: string
  promo_start: string | null
  promo_end: string | null
  discount_percent: number
  // promo only: the screen shows the time as well as the day
  show_time: boolean
  // the zone of promo_start and promo_end; shown in the admin only, never on the screen
  time_zone: TimeZone
  // when it shows, in the client's zone: "all" or the days picked (mon,tue,...); HH:MM from and until, 24:00 is midnight
  show_days: string
  show_from: string
  show_until: string
  has_picture: boolean // a picture or video is saved; a banner may have none
  // the picture is a video (MP4 or WebM), not an image
  video: boolean
  youtube_id: string // the video ID of the YouTube link, "" for none
  // banner only: the text under the label (the label is name)
  caption: string
  banner_format: BannerFormat | ''
  banner_position: BannerPosition | ''
  created_at: string
  updated_at: string
}

export type ApiToken = {
  id: number
  name: string
  created_at: string
  last_used_at: string | null
}

// A team role: owner does everything, editor changes groups, screens and promos, viewer only looks.
export type TeamRole = 'owner' | 'editor' | 'viewer'

// One sign-in of the client's team. you is true for the sign-in that is looking at the list.
export type TeamMember = {
  id: number
  email: string
  role: TeamRole
  you: boolean
  created_at: string
}

// The reply to creating a token. token is shown once and never again.
export type CreatedApiToken = {
  id: number
  name: string
  token: string
  created_at: string
}
