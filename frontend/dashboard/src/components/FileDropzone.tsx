import { useEffect, useMemo, useRef, useState, type DragEvent, type KeyboardEvent } from 'react'
import { useDialogGuard } from '../kit'
import { Film, ImageIcon, UploadCloud, X } from 'lucide-react'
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
  /** Largest allowed video, when videos are allowed. A video is checked against this instead of maxBytes. */
  maxVideoBytes?: number
  /** Said in the rejection message for a video, for example "90 MB". */
  maxVideoLabel?: string
  hint?: string
  /** Address of the file that is already saved. Shown as a thumbnail while no new file is chosen. */
  currentUrl?: string
  /** True when the saved file is a video. Its address has no file ending, so it cannot be told from the address. */
  currentIsVideo?: boolean
  /** Name shown next to the saved file, for example "Saved picture". Shown with an icon when there is no address. */
  currentLabel?: string
}

const VIDEO_ADDRESS = /\.(mp4|webm|mov|m4v|ogv)(\?|#|$)/i

// A thumbnail of an image or a video. A picture that does not load falls back to an icon.
function Thumb({ src, video }: { src?: string; video: boolean }) {
  const [broken, setBroken] = useState(false)
  if (!src || broken) {
    return <span className="grid size-16 shrink-0 place-items-center rounded-md bg-sunken text-muted" aria-hidden="true">{video ? <Film size={26} /> : <ImageIcon size={26} />}</span>
  }
  if (video) {
    return (
      <span className="relative block h-16 w-24 shrink-0 overflow-hidden rounded-md bg-sunken">
        {/* the first frame is the preview; #t= makes some browsers draw it */}
        <video src={`${src}#t=0.1`} muted playsInline preload="metadata" className="size-full object-cover" onError={() => setBroken(true)} />
        <span className="absolute bottom-1 left-1 inline-flex items-center gap-1 rounded bg-ink/70 px-1.5 py-0.5 text-[11px] text-white"><Film size={12} /> {t('Video')}</span>
      </span>
    )
  }
  return (
    <span className="block size-16 shrink-0 overflow-hidden rounded-md bg-sunken">
      <img src={src} alt="" className="size-full object-cover" onError={() => setBroken(true)} />
    </span>
  )
}

// Drag and drop for one file. Drop a file on the box, or click the box (or press Enter) to browse.
// Shows a thumbnail of the chosen file (or of the saved one), with a remove button for a chosen file.
export default function FileDropzone({ label, file, onFile, onReject, accept, acceptLabel, maxBytes, maxLabel, maxVideoBytes, maxVideoLabel, hint, currentUrl, currentIsVideo, currentLabel }: FileDropzoneProps) {
  const { markChanged } = useDialogGuard()
  const [over, setOver] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)
  const preview = useMemo(() => (file ? URL.createObjectURL(file) : undefined), [file])
  // The preview's address is freed when the file changes or the box goes away.
  useEffect(() => () => {
    if (preview) URL.revokeObjectURL(preview)
  }, [preview])

  function pick(list: FileList | null | undefined) {
    markChanged()
    const next = list?.[0]
    if (!next) return
    const isVideo = next.type.startsWith('video/')
    if (!accept.includes(next.type)) onReject(t('The file must be {type}.', { type: acceptLabel }))
    else if (isVideo && maxVideoBytes !== undefined && next.size > maxVideoBytes) onReject(t('The file must be {size} or less.', { size: maxVideoLabel ?? maxLabel }))
    else if (!isVideo && next.size > maxBytes) onReject(t('The file must be {size} or less.', { size: maxLabel }))
    else onFile(next)
  }

  function onDrop(e: DragEvent<HTMLDivElement>) {
    markChanged()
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
  const video = file ? file.type.startsWith('video/') : !!currentUrl && (currentIsVideo ?? VIDEO_ADDRESS.test(currentUrl))

  return (
    <div
      className={`relative rounded-lg border border-dashed bg-surface p-3 transition-colors ${over ? 'border-brand bg-brand-soft' : 'border-slate-300'}`}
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
        className="flex cursor-pointer items-center gap-3 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-brand/40"
        aria-label={t('{label}: drop a file here, or press Enter to browse', { label })}
        onClick={() => inputRef.current?.click()}
        onKeyDown={onKey}
      >
        {shown ? (
          <>
            <Thumb key={file ? preview : currentUrl} src={file ? preview : currentUrl} video={video} />
            <span className="grid min-w-0 gap-0.5 text-sm">
              <span className="truncate font-medium text-ink">{name}</span>
              <span className="text-xs text-muted">
                {file ? t('Saved when you press Save.') + ' ' : ''}{t('Drop another file here, or click to change it.')}
              </span>
              {hint && <span className="text-xs text-muted">{hint}</span>}
            </span>
          </>
        ) : (
          <>
            <span className="grid size-12 shrink-0 place-items-center rounded-full bg-sunken text-muted" aria-hidden="true"><UploadCloud size={22} /></span>
            <span className="grid min-w-0 gap-0.5 text-sm">
              <span className="text-body"><strong className="text-ink">{t('Click to choose a file')}</strong> {t('or drag it here')}</span>
              {hint && <span className="text-xs text-muted">{hint}</span>}
            </span>
          </>
        )}
      </div>
      {file && (
        <button type="button" className="absolute right-2 top-2 grid size-7 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink" aria-label={t('Remove {name}', { name: file.name })} data-dirty onClick={() => onFile(undefined)}>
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
