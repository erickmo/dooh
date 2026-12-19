import { useEffect } from 'react'

// The wallet changed: a purchase was made, or a paid order was bought. Every open view of the wallet (the top bar and
// the Billing page) listens and loads its numbers again.
const EVENT = 'dooh:billing-changed'

export function announceBillingChanged() {
  window.dispatchEvent(new Event(EVENT))
}

export function useBillingChanged(reload: () => void) {
  useEffect(() => {
    window.addEventListener(EVENT, reload)
    return () => window.removeEventListener(EVENT, reload)
  }, [reload])
}
