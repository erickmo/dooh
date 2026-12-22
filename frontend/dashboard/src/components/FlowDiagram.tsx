import { useCallback, useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from 'react'
import { Link } from 'react-router'
import { Images, Layers, Maximize, Minus, Monitor, Plus, Tv, type LucideIcon } from 'lucide-react'
import '../styles/dsh-flow.css'
import { t } from '../i18n'
import { Button } from '../kit'

// How the pieces fit together, drawn on a canvas you can drag and zoom: a screen group, its promo slides,
// its screens, and the TV browser. Each step opens its page; the TV browser is outside the app.
type Step = { title: string; note: string; icon: LucideIcon; to?: string; outside?: string }
const STEPS: Step[] = [
  { title: t('Screen group'), note: t('Holds the look, timing and logo.'), icon: Layers, to: '/groups' },
  { title: t('Promo slides'), note: t('Added on the group page.'), icon: Images, to: '/groups' },
  { title: t('Screens'), note: t('Each one shows its group.'), icon: Monitor, to: '/screens' },
  { title: t('TV browser'), note: t('Opens the screen link.'), icon: Tv, outside: t('On the TV, not in this app') },
]
const DESCRIPTION = t('A screen group holds the look and the promo slides. Its screens show them. Each screen opens its link in the TV browser.')

// Node size per layout: wider and shorter when stacked, so the text stays big enough on a phone.
const SIZE = { row: { w: 200, h: 150 }, column: { w: 280, h: 130 } }
const GAP = 72
const GAP_V = 32 // tighter when stacked, so the steps stay readable on a phone
const PAD = 24
const MIN_K = 0.4
const MAX_K = 2.5
const NARROW = 560 // below this width the steps stack top to bottom

type View = { x: number; y: number; k: number }
const clampK = (k: number) => Math.min(MAX_K, Math.max(MIN_K, k))

export default function FlowDiagram() {
  const viewportRef = useRef<HTMLDivElement>(null)
  const [vertical, setVertical] = useState(false)
  const [view, setView] = useState<View>({ x: 0, y: 0, k: 1 })
  const pointers = useRef(new Map<number, { x: number; y: number }>())
  const gesture = useRef<{ dist: number; mid: { x: number; y: number }; moved: boolean }>({ dist: 0, mid: { x: 0, y: 0 }, moved: false })

  const { w: NODE_W, h: NODE_H } = vertical ? SIZE.column : SIZE.row
  const pos = (i: number) => (vertical ? { x: 0, y: i * (NODE_H + GAP_V) } : { x: i * (NODE_W + GAP), y: 0 })
  const worldW = vertical ? NODE_W : STEPS.length * NODE_W + (STEPS.length - 1) * GAP
  const worldH = vertical ? STEPS.length * NODE_H + (STEPS.length - 1) * GAP_V : NODE_H

  const fit = useCallback(() => {
    const el = viewportRef.current
    if (!el) return
    const { width, height } = el.getBoundingClientRect()
    const k = clampK(Math.min((width - PAD * 2) / worldW, (height - PAD * 2) / worldH, 1.2))
    setView({ k, x: (width - worldW * k) / 2, y: (height - worldH * k) / 2 })
  }, [worldW, worldH])

  // Pick the layout from the canvas width, and fit again when the canvas changes size.
  useLayoutEffect(() => {
    const el = viewportRef.current
    if (!el) return
    const ro = new ResizeObserver(([entry]) => setVertical(entry.contentRect.width < NARROW))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])
  useLayoutEffect(() => {
    fit()
    const el = viewportRef.current
    if (!el) return
    const ro = new ResizeObserver(() => fit())
    ro.observe(el)
    return () => ro.disconnect()
  }, [fit])

  // Zoom by a factor around a point in the canvas (in canvas pixels).
  const zoomAt = useCallback((factor: number, px: number, py: number) => {
    setView((v) => {
      const k = clampK(v.k * factor)
      const r = k / v.k
      return { k, x: px - (px - v.x) * r, y: py - (py - v.y) * r }
    })
  }, [])
  const zoomCenter = (factor: number) => {
    const el = viewportRef.current
    if (el) zoomAt(factor, el.clientWidth / 2, el.clientHeight / 2)
  }

  // Wheel zoom needs a non-passive listener so the page does not scroll at the same time.
  useEffect(() => {
    const el = viewportRef.current
    if (!el) return
    const onWheel = (e: WheelEvent) => {
      e.preventDefault()
      const r = el.getBoundingClientRect()
      zoomAt(Math.exp(-e.deltaY * 0.0015), e.clientX - r.left, e.clientY - r.top)
    }
    el.addEventListener('wheel', onWheel, { passive: false })
    return () => el.removeEventListener('wheel', onWheel)
  }, [zoomAt])

  // One pointer pans, two pointers pinch. A small move still counts as a click on a step.
  const summary = () => {
    const pts = [...pointers.current.values()]
    const mid = { x: pts.reduce((s, p) => s + p.x, 0) / pts.length, y: pts.reduce((s, p) => s + p.y, 0) / pts.length }
    const dist = pts.length > 1 ? Math.hypot(pts[0].x - pts[1].x, pts[0].y - pts[1].y) : 0
    return { mid, dist }
  }
  const onPointerDown = (e: PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) return
    pointers.current.set(e.pointerId, { x: e.clientX, y: e.clientY })
    gesture.current = { ...summary(), moved: pointers.current.size > 1 }
  }
  const onPointerMove = (e: PointerEvent<HTMLDivElement>) => {
    if (!pointers.current.has(e.pointerId)) return
    pointers.current.set(e.pointerId, { x: e.clientX, y: e.clientY })
    const g = gesture.current
    const { mid, dist } = summary()
    const dx = mid.x - g.mid.x
    const dy = mid.y - g.mid.y
    if (!g.moved && Math.hypot(dx, dy) < 4) return
    if (!g.moved) {
      g.moved = true
      e.currentTarget.setPointerCapture(e.pointerId) // only once dragging, so a plain click still reaches the step
    }
    setView((v) => ({ ...v, x: v.x + dx, y: v.y + dy }))
    if (g.dist && dist) {
      const r = e.currentTarget.getBoundingClientRect()
      zoomAt(dist / g.dist, mid.x - r.left, mid.y - r.top)
    }
    gesture.current = { mid, dist, moved: true }
  }
  const onPointerUp = (e: PointerEvent<HTMLDivElement>) => {
    pointers.current.delete(e.pointerId)
    if (pointers.current.size) gesture.current = { ...summary(), moved: true }
  }

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const step = 40
    const moves: Record<string, [number, number]> = { ArrowLeft: [step, 0], ArrowRight: [-step, 0], ArrowUp: [0, step], ArrowDown: [0, -step] }
    if (moves[e.key]) setView((v) => ({ ...v, x: v.x + moves[e.key][0], y: v.y + moves[e.key][1] }))
    else if (e.key === '+' || e.key === '=') zoomCenter(1.2)
    else if (e.key === '-') zoomCenter(1 / 1.2)
    else if (e.key === '0') fit()
    else return
    e.preventDefault()
  }

  return (
    <div className="dsh-flow" role="region" aria-label={t('How it fits together')} aria-describedby="dsh-flow-desc">
      <p id="dsh-flow-desc" className="sr-only">
        {DESCRIPTION} {t('Use the arrow keys to move the picture, plus and minus to zoom, and 0 to fit it.')}
      </p>
      <div className="dsh-flow-bar">
        <p className="dsh-flow-hint">{t('Drag to move the picture. Scroll or pinch to zoom. Click a step to open its page.')}</p>
        <div className="dsh-flow-tools">
          <Button variant="secondary" size="icon" aria-label={t('Zoom in')} title={t('Zoom in')} onClick={() => zoomCenter(1.2)}>
            <Plus size={16} aria-hidden="true" />
          </Button>
          <Button variant="secondary" size="icon" aria-label={t('Zoom out')} title={t('Zoom out')} onClick={() => zoomCenter(1 / 1.2)}>
            <Minus size={16} aria-hidden="true" />
          </Button>
          <Button variant="secondary" size="icon" aria-label={t('Fit the whole picture')} title={t('Fit the whole picture')} onClick={fit}>
            <Maximize size={16} aria-hidden="true" />
          </Button>
        </div>
      </div>
      <div
        ref={viewportRef}
        className="dsh-flow-viewport"
        tabIndex={0}
        aria-label={t('Picture of the steps. Arrow keys move it, plus and minus zoom.')}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
        onClickCapture={(e) => {
          if (gesture.current.moved) {
            e.preventDefault()
            e.stopPropagation()
            gesture.current.moved = false
          }
        }}
        onKeyDown={onKeyDown}
        style={{
          backgroundSize: `${24 * view.k}px ${24 * view.k}px`,
          backgroundPosition: `${view.x}px ${view.y}px`,
        }}
      >
        <div className="dsh-flow-world" style={{ transform: `translate(${view.x}px, ${view.y}px) scale(${view.k})` }}>
          <svg className="dsh-flow-edges" width={worldW} height={worldH} aria-hidden="true">
            <defs>
              <marker id="dsh-flow-arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
                <path d="M1 1 L9 5 L1 9" className="dsh-flow-arrow-head" />
              </marker>
            </defs>
            {STEPS.slice(0, -1).map((step, i) => {
              const a = pos(i)
              const b = pos(i + 1)
              const d = vertical
                ? `M${NODE_W / 2} ${a.y + NODE_H + 6} L${NODE_W / 2} ${b.y - 8}`
                : `M${a.x + NODE_W + 6} ${NODE_H / 2} L${b.x - 8} ${NODE_H / 2}`
              return (
                <g key={step.title}>
                  <path d={d} className="dsh-flow-edge" />
                  <path d={d} className="dsh-flow-edge-flow" markerEnd="url(#dsh-flow-arrow)" />
                </g>
              )
            })}
          </svg>
          {STEPS.map((step, i) => {
            const Icon = step.icon
            const p = pos(i)
            const body = (
              <>
                <span className="dsh-flow-node-top">
                  <span className="dsh-flow-icon" aria-hidden="true">
                    <Icon size={18} strokeWidth={2} />
                  </span>
                  <span className="dsh-flow-num" aria-hidden="true">
                    {i + 1}
                  </span>
                </span>
                <span className="dsh-flow-title">{step.title}</span>
                <span className="dsh-flow-note">{step.note}</span>
                {step.outside && <span className="dsh-flow-outside">{step.outside}</span>}
                {step.to && <span className="dsh-flow-open">{t('Open')}</span>}
              </>
            )
            const style = { left: p.x, top: p.y, width: NODE_W, height: NODE_H }
            return step.to ? (
              <Link key={step.title} to={step.to} className="dsh-flow-node" style={style} draggable={false} aria-label={t('Step {n}: {title}. {note} Open the page.', { n: i + 1, title: step.title, note: step.note })}>
                {body}
              </Link>
            ) : (
              <div key={step.title} className="dsh-flow-node is-outside" style={style} role="group" aria-label={t('Step {n}: {title}. {note} {outside}.', { n: i + 1, title: step.title, note: step.note, outside: step.outside ?? '' })}>
                {body}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
