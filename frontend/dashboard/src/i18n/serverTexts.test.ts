// @vitest-environment jsdom
import { readdirSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { cwd } from 'node:process'
import { describe, expect, it } from 'vitest'
import { hasTranslation } from './index'

// The server writes its messages in English. api.ts shows one in Indonesian when the dictionary has the exact text.
// These are the messages a visitor can meet on the sign-in, sign-up and confirm pages. Each must still be in the
// server code word for word and have an Indonesian entry, so a reworded server message fails here, not on the screen.
// The tests run from frontend/dashboard, so the server code is two folders up.
const SERVER_DIR = resolve(cwd(), '../../backend/api/internal/server')

const FUNNEL = [
  'Wrong email or password. If you just signed up, open the link in your email first.',
  'Too many wrong tries. Wait 10 minutes and try again.',
  'This client is turned off. Ask your developer.',
  'Sign-up is not open yet.',
  'Too many sign-up tries from this address. Try again in an hour.',
  'Enter your company name, up to 100 letters.',
  'Enter a valid email address.',
  'The password must be 8 to 200 characters.',
  'Pick a time zone from the list.',
  'Too many tries. Try again in an hour.',
  'This link is wrong or has expired. Send a new link from the sign-up page.',
  'Enter the password you chose at sign-up.',
  'This link was already used, or a newer link replaced it. Sign in instead, or send a new link.',
  'That is not the password you chose at sign-up.',
  'This sign-in is for the developer console. Use the console address instead.',
  'The form could not be read. Refresh the page and try again.',
  'Something went wrong. Check the server log.',
  'Password reset by email is not open yet. Ask the person who set up your account.',
  'This link is wrong or has expired. Ask for a new link on the sign-in page.',
  'This link was already used, or a newer link replaced it. Ask for a new link on the sign-in page.',
  'This sign-in is for clients. Use the client dashboard address instead.',
]

describe('server texts of the sign-up funnel', () => {
  it('each is in the server code and has an Indonesian entry', () => {
    const go = readdirSync(SERVER_DIR)
      .filter((name) => name.endsWith('.go') && !name.endsWith('_test.go'))
      .map((name) => readFileSync(resolve(SERVER_DIR, name), 'utf8'))
      .join('\n')
    expect(go.length).toBeGreaterThan(0)
    for (const text of FUNNEL) {
      expect(go.includes(`"${text}"`), `the server no longer says: ${text}`).toBe(true)
      expect(hasTranslation(text), `no Indonesian entry for: ${text}`).toBe(true)
    }
  })
})
