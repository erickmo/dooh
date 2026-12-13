import type { ReactNode } from 'react'
import Dialog from './Dialog'

export type WizardStep = { label: string; hint?: string }

// Form dialog. Fixed size, two panes: the steps on the left (one step is fine), the current step's fields on the right.
// Buttons go in the footer, never inside the form. Use a form id and a footer button with form="that id".
export default function WizardDialog({
  open,
  title,
  steps,
  current = 0,
  onDismiss,
  footer,
  children,
}: {
  open: boolean
  title: string
  steps: WizardStep[]
  current?: number
  onDismiss: () => void
  footer: ReactNode
  children: ReactNode
}) {
  return (
    <Dialog open={open} title={title} onDismiss={onDismiss} size="wizard" footer={footer}>
      <div className="wizard">
        <ol className="wizard-steps" aria-label="Steps">
          {steps.map((step, i) => (
            <li key={step.label} aria-current={i === current ? 'step' : undefined}>
              <span className="wizard-num">{i + 1}</span>
              <span>
                <strong>{step.label}</strong>
                {step.hint && <small>{step.hint}</small>}
              </span>
            </li>
          ))}
        </ol>
        <div className="wizard-body">{children}</div>
      </div>
    </Dialog>
  )
}
