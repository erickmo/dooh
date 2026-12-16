// How the pieces fit together, drawn as a small picture: a station group, its promo slides, its screens, and the TV browser.
// The same meaning is in the aria label, so screen readers get it too. On a narrow screen the picture scrolls sideways.
const STEPS = [
  { title: 'Station group', note: 'look, timing, logo' },
  { title: 'Promo slides', note: 'added on group page' },
  { title: 'Screens', note: 'each shows its group' },
  { title: 'TV browser', note: 'opens the screen link' },
]

export default function FlowDiagram() {
  return (
    <div className="flow-wrap" role="region" aria-label="How it fits together" tabIndex={0}>
      <svg
        className="flow-diagram"
        viewBox="0 0 720 96"
        role="img"
        aria-label="A station group holds the look and the promo slides. Its screens show them. Each screen opens its link in the TV browser."
      >
        <defs>
          <marker id="flow-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
            <path d="M0 0 L10 5 L0 10 z" className="flow-arrow-head" />
          </marker>
        </defs>
        {STEPS.map((step, i) => {
          const x = i * 190
          return (
            <g key={step.title}>
              <rect x={x} y={8} width={150} height={72} rx={10} className="flow-step" />
              <text x={x + 75} y={36} textAnchor="middle" className="flow-title">
                {step.title}
              </text>
              <text x={x + 75} y={58} textAnchor="middle" className="flow-note">
                {step.note}
              </text>
              {i < STEPS.length - 1 && (
                <line x1={x + 154} y1={44} x2={x + 186} y2={44} className="flow-line" markerEnd="url(#flow-arrow)" />
              )}
            </g>
          )
        })}
      </svg>
    </div>
  )
}
