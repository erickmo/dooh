import { useEffect, useMemo, useRef, useState, type DragEvent, type KeyboardEvent } from 'react'
import { Film, ImageIcon, UploadCloud, X } from 'lucide-react'
import '../styles/cd-content.css'
import { t } from '../i18n'

export type FileDropzoneProps = {
  /** Accessible name of the drop box, for example "Logo". */
  label: string
  file?: File
  onFile: (file: File | undefined) => void
  /** Called with a message when the dropped or browsed file is not allowed. The file is not kept. */
  onReject: (message: string) => void
  /** Allowed file types, for example ["image/png"]. */
  accept: string[]
  /** Said in the rejection message, for example "a JPEG, PNG or WebP image". */
  acceptLabel: string
  maxBytes: number
  /** Said in the rejection message, for example "5 MB". */
  maxLabel: string
  hint?: string
  /** Address of the file that is already saved. Shown as a thumbnail while no new file is chosen. */
  currentUrl?: string
  /** Name shown next to the saved file, for example "Saved picture". Shown with an icon when there is no address. */
  currentLabel?: string
}

const VIDEO_ADDRESS = /\.(mp4|webm|mov|m4v|ogv)(\?|#|$)/i

// A thumbnail of an image or a video. A picture that does not load falls back to an icon.
function Thumb({ src, video }: { src?: string; video: boolean }) {
  const [broken, setBroken] = useState(false)
  if (!src || broken) {
    return <span className="cd-thumb cd-thumb-icon" aria-hidden="true">{video ? <Film size={26} /> : <ImageIcon size={26} />}</span>
  }
  if (video) {
    return (
      <span className="cd-thumb">
        {/* the first frame is the preview; #t= makes some browsers draw it */}
        <video src={`${src}#t=0.1`} muted playsInline preload="metadata" onError={() => setBroken(true)} />
        <span className="cd-thumb-badge"><Film size={12} /> {t('Video')}</span>
      </span>
    )
  }
  return (
    <span className="cd-thumb">
      <img src={src} alt="" onError={() => setBroken(true)} />
    </span>
  )
}

// Drag and drop for one file. Drop a file on the box, or click the box (or press Enter) to browse.
// Shows a thumbnail of the chosen file (or of the saved one), with a remove button for a chosen file.
export default function FileDropzone({ label, file, onFile, onReject, accept, acceptLabel, maxBytes, maxLabel, hint, currentUrl, currentLabel }: FileDropzoneProps) {
  const [over, setOver] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)
  const preview = useMemo(() => (file ? URL.createObjectURL(file) : undefined), [file])
  // The preview's address is freed when the file changes or the box goes away.
  useEffect(() => () => {
    if (preview) URL.revokeObjectURL(preview)
  }, [preview])

  function pick(list: FileList | null | undefined) {
    const next = list?.[0]
    if (!next) return
    if (!accept.includes(next.type)) onReject(t('The file must be {type}.', { type: acceptLabel }))
    else if (next.size > maxBytes) onReject(t('The file must be {size} or less.', { size: maxLabel }))
    else onFile(next)
  }

  function onDrop(e: DragEvent<HTMLDivElement>) {
    e.preventDefault()
    setOver(false)
    pick(e.dataTransfer.files)
  }

  function onKey(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      inputRef.current?.click()
    }
  }

  const saved = !file && (currentUrl || currentLabel)
  const shown = file || saved
  const name = file ? file.name : (currentLabel ?? t('Saved file'))
  const video = file ? file.type.startsWith('video/') : !!currentUrl && VIDEO_ADDRESS.test(currentUrl)

  return (
    <div
      className={`cd-drop ${over ? 'is-over' : ''} ${shown ? 'has-file' : ''}`}
      onDragEnter={(e) => {
        e.preventDefault()
        setOver(true)
      }}
      onDragOver={(e) => e.preventDefault()}
      onDragLeave={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setOver(false)
      }}
      onDrop={onDrop}
    >
      <div
        role="button"
        tabIndex={0}
        className="cd-drop-area"
        aria-label={t('{label}: drop a file here, or press Enter to browse', { label })}
        onClick={() => inputRef.current?.click()}
        onKeyDown={onKey}
      >
        {shown ? (
          <>
            <Thumb key={file ? preview : currentUrl} src={file ? preview : currentUrl} video={video} />
            <span className="cd-drop-text">
              <span className="cd-drop-name">{name}</span>
              <span className="cd-drop-sub">
                {file ? t('Saved when you press Save.') + ' ' : ''}{t('Drop another file here, or click to change it.')}
              </span>
              {hint && <span className="cd-drop-hint">{hint}</span>}
            </span>
          </>
        ) : (
          <>
            <span className="cd-drop-icon" aria-hidden="true"><UploadCloud size={22} /></span>
            <span className="cd-drop-text cd-drop-center">
              <span className="cd-drop-name"><strong>{t('Click to choose a file')}</strong> {t('or drag it here')}</span>
              {hint && <span className="cd-drop-hint">{hint}</span>}
            </span>
          </>
        )}
      </div>
      {file && (
        <button type="button" className="icon-btn small cd-drop-remove" aria-label={t('Remove {name}', { name: file.name })} onClick={() => onFile(undefined)}>
          <X size={14} />
        </button>
      )}
      {/* outside the clickable box, so a click does not open the file browser twice */}
      <input
        ref={inputRef}
        type="file"
        accept={accept.join(',')}
        hidden
        aria-label={label}
        onChange={(e) => {
          pick(e.target.files)
          e.target.value = ''
        }}
      />
    </div>
  )
}
