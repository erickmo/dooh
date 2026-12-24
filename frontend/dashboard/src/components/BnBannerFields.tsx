import type { BannerFormat, BannerPosition, Content } from '../types'
import { BN_FORMATS, BN_POSITIONS, bnBox, bnPlaceText, youtubePicture } from './BnBanner'
import '../styles/bn-banner.css'
import { t } from '../i18n'

// A small drawing of a wide (16:9) screen with the banner box in its place and size.
// The box is full width at the top, bottom or middle, and full height on the left or right.
export function BnScreenPreview({ label, caption, format, position, media, video, others = [], compact = false }: { label: string; caption: string; format: string; position: string; media?: string; video?: boolean; others?: Content[]; compact?: boolean }) {
  return (
    <span className={`bn-screen${compact ? ' is-compact' : ''}`} aria-hidden="true">
      <span className="bn-screen-rest" />
      {others.map((o) => {
        const [left, top, width, height] = bnBox(o).map((n) => `${n}%`)
        return (
          <span key={o.id} className="bn-other" style={{ left, top, width, height }}>
            {o.youtube_id && <img src={youtubePicture(o.youtube_id)} alt="" />}
            <span>{o.name || t('Banner')}</span>
          </span>
        )
      })}
      <span className={`bn-box${media ? ' has-media' : ''}`} data-format={format || 'full'} data-position={format === 'full' ? 'full' : position || 'bottom'}>
        {media && (video ? <video key={media} src={`${media}#t=0.1`} muted playsInline preload="metadata" /> : <img key={media} src={media} alt="" />)}
        {(label || !media) && <span className="bn-box-label">{label || t('Your label')}</span>}
        {!compact && caption && <span className="bn-box-caption">{caption}</span>}
      </span>
    </span>
  )
}

// The size and position choices of a banner, with a live preview. Both are radio groups, so arrow keys move the choice.
export default function BnBannerFields({
  label,
  caption,
  format,
  position,
  media,
  video,
  others,
  onFormat,
  onPosition,
}: {
  label: string
  caption: string
  format: BannerFormat
  position: BannerPosition
  media?: string // the address of the banner's picture or video, for the drawing
  video?: boolean
  others: Content[] // the other banners of the group, drawn in their places
  onFormat: (v: BannerFormat) => void
  onPosition: (v: BannerPosition) => void
}) {
  const whole = format === 'full'
  return (
    <div className="bn-place">
      <div className="bn-pickers">
        <fieldset className="bn-group">
          <legend className="bn-group-title">{t('Size')}</legend>
          <div className="bn-sizes">
            {BN_FORMATS.map((f) => (
              <label key={f.value} className={`bn-size${format === f.value ? ' is-on' : ''}`}>
                <input type="radio" name="bn-format" value={f.value} checked={format === f.value} onChange={() => onFormat(f.value)} />
                <span className="bn-size-icon" aria-hidden="true">
                  <span className="bn-size-fill" data-format={f.value} />
                </span>
                <span className="bn-size-text">{f.label}</span>
              </label>
            ))}
          </div>
        </fieldset>

        <fieldset className="bn-group" disabled={whole}>
          <legend className="bn-group-title">{t('Position')}</legend>
          <div className="bn-pad">
            {BN_POSITIONS.map((p) => (
              <label key={p.value} className={`bn-pos bn-pos-${p.value}${!whole && position === p.value ? ' is-on' : ''}`}>
                <input type="radio" name="bn-position" value={p.value} checked={position === p.value} onChange={() => onPosition(p.value)} />
                <span>{p.label}</span>
              </label>
            ))}
          </div>
          <p className="hint muted small bn-group-hint">{whole ? t('A banner on the whole screen has no position to pick.') : t('Where the banner sits on the screen.')}</p>
        </fieldset>
      </div>

      <figure className="bn-preview">
        <BnScreenPreview label={label} caption={caption} format={format} position={position} media={media} video={video} others={others} />
        <figcaption className="bn-preview-text">
          <strong>{t('Preview:')}</strong> {bnPlaceText(format, position)}
        </figcaption>
      </figure>
    </div>
  )
}
