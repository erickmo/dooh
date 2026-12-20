// The sign-in token from the email and password sign-in. Kept in localStorage under promo.token.
const KEY = 'promo.token'

export function getToken(): string | null {
  try {
    return localStorage.getItem(KEY)
  } catch {
    return null // storage blocked: the user is sent to sign-in
  }
}

export function setToken(token: string) {
  try {
    localStorage.setItem(KEY, token)
  } catch {
    // storage blocked: nothing to keep
  }
}

export function clearToken() {
  try {
    localStorage.removeItem(KEY)
    localStorage.removeItem(ROLE_KEY)
  } catch {
    // nothing stored
  }
}

// The team role of the signed-in sign-in: "owner", "editor" or "viewer". Kept next to the token, so pages can hide
// what this sign-in may not do. The server checks every change anyway; a role changed by the owner shows at the next sign-in.
const ROLE_KEY = 'promo.role'

export function getRole(): string | null {
  try {
    return localStorage.getItem(ROLE_KEY)
  } catch {
    return null
  }
}

export function setRole(role: string) {
  try {
    localStorage.setItem(ROLE_KEY, role)
  } catch {
    // storage blocked: nothing to keep
  }
}
