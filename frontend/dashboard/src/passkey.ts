// Fingerprint sign-in (passkeys). The device checks the finger, face or screen lock and signs a one-time challenge.
// The console has its own copy of this file.
import { api, ApiError } from './api'
import { t } from './i18n'

type Start = { options: Record<string, unknown>; ticket: string }

// The server sends and reads binary values as base64url text; the browser works with buffers.
function toBuffer(text: string): ArrayBuffer {
  const raw = atob(text.replace(/-/g, '+').replace(/_/g, '/'))
  return Uint8Array.from(raw, (c) => c.charCodeAt(0)).buffer
}
function toText(buffer: ArrayBuffer | null): string | undefined {
  if (!buffer) return undefined
  return btoa(String.fromCharCode(...new Uint8Array(buffer))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}
type Listed = { id: string; type: 'public-key'; transports?: AuthenticatorTransport[] }
const listed = (list: unknown) => ((list ?? []) as Listed[]).map((c) => ({ ...c, id: toBuffer(c.id) }))

// True when this device has a fingerprint reader, face check or screen lock that the browser can use.
export async function fingerprintReady(): Promise<boolean> {
  try {
    return await window.PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
  } catch {
    return false // an old browser, or a page without https
  }
}

// The browser's own errors are technical. Each becomes one plain sentence.
function plain(e: unknown): unknown {
  if (e instanceof ApiError || !(e instanceof DOMException)) return e
  if (e.name === 'InvalidStateError') return new Error(t('This device is already added.'))
  if (e.name === 'NotAllowedError' || e.name === 'AbortError') return new Error(t('The fingerprint check was cancelled or took too long. Try again.'))
  return new Error(t('This device cannot use fingerprint sign-in here.'))
}

// The kind of device is enough to tell the rows of the list apart.
function deviceName(): string {
  const kinds: [RegExp, string][] = [[/iPhone/, 'iPhone'], [/iPad/, 'iPad'], [/Android/, 'Android'], [/Windows/, 'Windows'], [/Mac/, 'Mac'], [/CrOS/, 'Chromebook'], [/Linux/, 'Linux']]
  return kinds.find(([re]) => re.test(navigator.userAgent))?.[1] ?? 'Device'
}

// What the server needs from every answer of the device.
function common(cred: PublicKeyCredential) {
  return { id: cred.id, rawId: toText(cred.rawId), type: cred.type, authenticatorAttachment: cred.authenticatorAttachment ?? undefined, clientExtensionResults: {} }
}

export async function addFingerprint(base: string, password: string): Promise<void> {
  const { options, ticket } = await api<Start>('POST', `${base}/passkeys/start`, { password })
  try {
    const user = options.user as { id: string; name: string; displayName: string }
    const cred = (await navigator.credentials.create({
      publicKey: {
        ...(options as unknown as PublicKeyCredentialCreationOptions),
        challenge: toBuffer(options.challenge as string),
        user: { ...user, id: toBuffer(user.id) },
        excludeCredentials: listed(options.excludeCredentials),
      },
    })) as PublicKeyCredential
    const r = cred.response as AuthenticatorAttestationResponse
    await api('POST', `${base}/passkeys/finish`, {
      ticket,
      name: deviceName(),
      credential: { ...common(cred), response: { clientDataJSON: toText(r.clientDataJSON), attestationObject: toText(r.attestationObject), transports: r.getTransports?.() } },
    })
  } catch (e) {
    throw plain(e)
  }
}

export async function fingerprintSignIn<T>(): Promise<T> {
  const { options, ticket } = await api<Start>('POST', '/passkey/login/start')
  try {
    const cred = (await navigator.credentials.get({
      publicKey: {
        ...(options as unknown as PublicKeyCredentialRequestOptions),
        challenge: toBuffer(options.challenge as string),
        allowCredentials: listed(options.allowCredentials),
      },
    })) as PublicKeyCredential
    const r = cred.response as AuthenticatorAssertionResponse
    return await api<T>('POST', '/passkey/login/finish', {
      ticket,
      credential: {
        ...common(cred),
        response: { clientDataJSON: toText(r.clientDataJSON), authenticatorData: toText(r.authenticatorData), signature: toText(r.signature), userHandle: toText(r.userHandle) },
      },
    })
  } catch (e) {
    throw plain(e)
  }
}
