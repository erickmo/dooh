import { useState } from 'react'
import { Layers, Monitor, Palette } from 'lucide-react'
import { Button, Dialog } from '../kit'
import { sectionTag } from '../data/sections'
import { styleLabel, styleOf } from '../data/styles'
import { count } from '../format'
import type { Template } from '../types'
import '../styles/templates.css'
import { t } from '../i18n'

// The picture of a look. Thumbnails are PNGs of the real player with sample promos.
// When one is missing, draw one box per section so the card never shows a broken image.
export function TplThumb({ t: tpl, large }: { t: Template; large?: boolean }) {
  const [broken, setBroken] = useState(false)
  if (broken) {
    return (
      <div className={`tpl-thumb tpl-thumb-drawn${large ? ' tpl-thumb-large' : ''}`} role="img" aria-label={t('Drawing of the {name} look', { name: tpl.name })}>
        {Array.from({ length: Math.max(1, tpl.sections) }, (_, i) => <span key={i} />)}
      </div>
    )
  }
  return <img className={`tpl-thumb${large ? ' tpl-thumb-large' : ''}`} src={`/thumbs/${tpl.id}.webp`} alt={t('Picture of the {name} look', { name: tpl.name })} onError={() => setBroken(true)} />
}

// Read only: a bigger picture of one look. Nothing here changes anything.
export default function TplPreviewDialog({ template, description, onClose }: { template: Template | null; description: string; onClose: () => void }) {
  return (
    <Dialog
      open={template !== null}
      wide
      closeLabel={t('Close preview')}
      onClose={onClose}
      title={template ? template.name : ''}
      footer={
        <Button variant="secondary" onClick={onClose}>
          {t('Close')}
        </Button>
      }
    >
      {template && (
        <div className="grid gap-4">
          <p className="ui3-muted">{t('How this look shows on a screen, with sample promos.')}</p>
          <div className="tpl-preview-screen">
            {/* key: a fresh picture per look, so a missing one for the last look does not stick */}
            <TplThumb key={template.id} t={template} large />
          </div>
          {description && <p className="tpl-preview-desc">{description}</p>}
          <ul className="tpl-facts">
            {styleOf(template.id) && (
              <li>
                <Palette size={14} aria-hidden /> {t('Style: {style}', { style: styleLabel(styleOf(template.id)!) })}
              </li>
            )}
            <li>
              <Layers size={14} aria-hidden /> {t('Shows {sections}', { sections: sectionTag(template.sections) })}
            </li>
            <li>
              <Monitor size={14} aria-hidden /> {template.screen_count === 0 ? t('Not on any screen yet') : t('Used on {count}', { count: count(template.screen_count, 'screen', 'screens') })}
            </li>
          </ul>
          <p className="ui3-muted text-xs">{t('The pictures and prices here are samples. Your screens show your own promos.')}</p>
        </div>
      )}
    </Dialog>
  )
}
