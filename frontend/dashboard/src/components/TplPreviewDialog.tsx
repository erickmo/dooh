import { useState } from 'react'
import { Layers, Monitor, Palette } from 'lucide-react'
import Dialog from './Dialog'
import { sectionTag } from '../data/sections'
import { styleLabel, styleOf } from '../data/styles'
import { count } from '../format'
import type { Template } from '../types'
import '../styles/templates.css'

// The picture of a look. Thumbnails are PNGs of the real player with sample promos.
// When one is missing, draw one box per section so the card never shows a broken image.
export function TplThumb({ t, large }: { t: Template; large?: boolean }) {
  const [broken, setBroken] = useState(false)
  if (broken) {
    return (
      <div className={`tpl-thumb tpl-thumb-drawn${large ? ' tpl-thumb-large' : ''}`} role="img" aria-label={`Drawing of the ${t.name} look`}>
        {Array.from({ length: Math.max(1, t.sections) }, (_, i) => <span key={i} />)}
      </div>
    )
  }
  return <img className={`tpl-thumb${large ? ' tpl-thumb-large' : ''}`} src={`/thumbs/${t.id}.png`} alt={`Picture of the ${t.name} look`} onError={() => setBroken(true)} />
}

// Read only: a bigger picture of one look. Nothing here changes anything.
export default function TplPreviewDialog({ template, description, onClose }: { template: Template | null; description: string; onClose: () => void }) {
  return (
    <Dialog
      open={template !== null}
      size="lg"
      title={template ? template.name : ''}
      description="How this look shows on a screen, with sample promos."
      closeLabel="Close preview"
      onDismiss={onClose}
      footer={
        <button type="button" className="btn-outline" onClick={onClose}>
          Close
        </button>
      }
    >
      {template && (
        <div className="tpl-preview">
          <div className="tpl-preview-screen">
            {/* key: a fresh picture per look, so a missing one for the last look does not stick */}
            <TplThumb key={template.id} t={template} large />
          </div>
          {description && <p className="tpl-preview-desc">{description}</p>}
          <ul className="tpl-facts">
            {styleOf(template.id) && (
              <li>
                <Palette size={14} aria-hidden /> Style: {styleLabel(styleOf(template.id)!)}
              </li>
            )}
            <li>
              <Layers size={14} aria-hidden /> Shows {sectionTag(template.sections)}
            </li>
            <li>
              <Monitor size={14} aria-hidden /> {template.station_count === 0 ? 'Not on any screen yet' : `Used on ${count(template.station_count, 'screen', 'screens')}`}
            </li>
          </ul>
          <p className="muted small">The pictures and prices here are samples. Your screens show your own promos.</p>
        </div>
      )}
    </Dialog>
  )
}
