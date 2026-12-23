import { useState } from 'react'
import { Button, ButtonLink, Dialog, FormField, SelectInput } from '../kit'
import type { Screen } from '../types'
import { t } from '../i18n'

// The group as its screens show it: the real player in a frame. ?preview tells the server not to count it as a TV.
// Each screen has its own size, and may have its own look, so the person picks which one to see.
export default function GroupPreviewDialog({ name, screens, onAddScreen, onClose }: { name: string; screens: Screen[]; onAddScreen: () => void; onClose: () => void }) {
  const [id, setID] = useState(() => (screens.find((s) => s.connection !== 'off') ?? screens[0])?.id)
  const screen = screens.find((s) => s.id === id) ?? screens[0]
  const address = screen && `${screen.screen_path}?preview=1`

  return (
    <Dialog
      open
      wide
      title={t('Preview of {group}', { group: name })}
      closeLabel={t('Close preview')}
      onClose={onClose}
      footer={
        <>
          {address && screen.connection !== 'off' && (
            <ButtonLink variant="secondary" href={address} target="_blank" rel="noopener noreferrer">
              {t('Open full screen')}
            </ButtonLink>
          )}
          <Button data-cancel onClick={onClose}>
            {t('Close')}
          </Button>
        </>
      }
    >
      {!screen && (
        <div className="ui3-empty">
          <strong>{t('This group has no screen yet')}</strong>
          <span>{t('Add a screen first. Then you can see here what it shows.')}</span>
          <div>
            <Button onClick={onAddScreen}>{t('New screen')}</Button>
          </div>
        </div>
      )}
      {screens.length > 1 && (
        <FormField id="gp-screen" label={t('Screen')}>
          <SelectInput id="gp-screen" value={screen?.id} onChange={(e) => setID(Number(e.target.value))}>
            {screens.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name} ({s.width} × {s.height})
              </option>
            ))}
          </SelectInput>
        </FormField>
      )}
      {screen &&
        (screen.connection === 'off' ? (
          <p className="ui3-error-box">{t('This screen is off, so there is nothing to show. A screen above your free ones needs a paid month.')}</p>
        ) : (
          <div className="grp-preview" style={{ aspectRatio: `${screen.width} / ${screen.height}`, maxWidth: `min(100% - 12px, calc(62dvh * ${screen.width / screen.height}))` }}>
            <iframe key={address} src={address} title={t('Preview of {group}', { group: name })} allow="autoplay; encrypted-media" />
          </div>
        ))}
    </Dialog>
  )
}
