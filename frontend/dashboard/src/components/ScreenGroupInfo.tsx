import { useState } from 'react'
import { ArrowDown, Info, Layers, Monitor } from 'lucide-react'
import Dialog from './Dialog'
import '../styles/screen-group-info.css'

// The (i) on a screen group's page: a picture of how the group and its screens connect.
export default function ScreenGroupInfo() {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button
        type="button"
        className="sgi-button"
        aria-label="How a screen group and its screens connect"
        title="How a screen group and its screens connect"
        onClick={() => setOpen(true)}
      >
        <Info size={18} aria-hidden="true" />
      </button>
      <Dialog
        open={open}
        size="lg"
        title="How a screen group and its screens connect"
        onDismiss={() => setOpen(false)}
        footer={
          <button type="button" className="btn-primary" onClick={() => setOpen(false)}>
            Got it
          </button>
        }
      >
        <div className="sgi">
          <div className="sgi-group">
            <span className="sgi-icon" aria-hidden="true">
              <Layers size={22} />
            </span>
            <strong>Screen group</strong>
            <span className="sgi-sub">Holds the promo slides, logo and news, and the look and timing.</span>
          </div>
          <div className="sgi-link">
            <ArrowDown size={18} aria-hidden="true" />
            <span>Feeds every screen in the group</span>
          </div>
          <div className="sgi-screens">
            <Screen name="Screen 1" />
            <Screen name="Screen 2" />
            <Screen name="Screen 3" own />
          </div>
          <p className="sgi-example">Example: one screen group with three screens.</p>
          <ol className="sgi-points">
            <li>
              <strong>Many screens, one group.</strong> Each screen belongs to one screen group only.
            </li>
            <li>
              <strong>Add slides once.</strong> Promo slides, the logo and the news are added on the group. Every screen in the group shows them.
            </li>
            <li>
              <strong>Look and timing.</strong> A screen that uses group settings takes the group&apos;s look and timing. Turn &quot;Use group settings&quot; on or off for each screen.
            </li>
          </ol>
        </div>
      </Dialog>
    </>
  )
}

function Screen({ name, own }: { name: string; own?: boolean }) {
  return (
    <div className="sgi-screen">
      <Monitor size={20} aria-hidden="true" />
      <strong>{name}</strong>
      <span className={own ? 'sgi-tag is-own' : 'sgi-tag'}>{own ? 'Own settings' : 'Uses group settings'}</span>
    </div>
  )
}
