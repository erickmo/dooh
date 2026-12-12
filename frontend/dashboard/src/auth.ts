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
  } catch {
    // nothing stored
  }
}
