import { useEffect, useMemo, useRef, useState, type DragEvent, type KeyboardEvent } from 'react'
import { UploadCloud, X } from 'lucide-react'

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
}

// Drag and drop for one file. Drop a file on the box, or click the box (or press Enter) to browse.
// Shows a small preview of the chosen file, with a remove button.
export default function FileDropzone({ label, file, onFile, onReject, accept, acceptLabel, maxBytes, maxLabel, hint }: FileDropzoneProps) {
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
    if (!accept.includes(next.type)) onReject(`The file must be ${acceptLabel}.`)
    else if (next.size > maxBytes) onReject(`The file must be ${maxLabel} or less.`)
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

  return (
    <div className="file-drop">
      {file && (
        <div className="file-drop-current">
          {preview && <img className="file-drop-thumb" src={preview} alt="" />}
          <span className="small file-drop-name">{file.name}</span>
          <button type="button" className="icon-btn small" aria-label={`Remove ${file.name}`} onClick={() => onFile(undefined)}>
            <X size={14} />
          </button>
        </div>
      )}
      <div
        role="button"
        tabIndex={0}
        className={`dropzone ${over ? 'over' : ''}`}
        aria-label={`${label}: drop a file here, or press Enter to browse`}
        onClick={() => inputRef.current?.click()}
        onKeyDown={onKey}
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
        <UploadCloud size={24} />
        <p>{file ? 'Drop another file to replace it, or click to browse' : 'Drag a file here, or click to browse'}</p>
        {hint && <p className="muted small">{hint}</p>}
      </div>
      {/* outside the box, so the box click does not open the browser twice */}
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
