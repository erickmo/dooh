import { useCallback, useRef, type InputHTMLAttributes, type Ref, type TextareaHTMLAttributes } from 'react';
import { t } from '../i18n';
import { Icon } from './Icon';

// size: default (40px) or small (32px). The native size attribute (a character width) is not used here, so it is left out.
export interface TextInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size'> {
  size?: 'default' | 'small';
  invalid?: boolean;
  ref?: Ref<HTMLInputElement>;
}

// A number box gets the shared stepper: an up and a down button, full height of the box. A step moves the value by the box's own
// step, min and max, and sends the same change event as typing, so the caller's onChange works as it is.
export function TextInput({ invalid, size = 'default', className = '', type, ref, ...rest }: TextInputProps) {
  const box = useRef<HTMLInputElement | null>(null);
  const setRef = useCallback(
    (node: HTMLInputElement | null) => {
      box.current = node;
      if (typeof ref === 'function') ref(node);
      else if (ref) (ref as { current: HTMLInputElement | null }).current = node;
    },
    [ref],
  );
  const input = <input ref={setRef} type={type} className={`ui3-input ${size === 'small' ? 'ui3-input--small' : ''} ${className}`} aria-invalid={invalid || undefined} {...rest} />;
  if (type !== 'number') return input;

  const step = (dir: 1 | -1) => {
    const node = box.current;
    if (!node || node.disabled || node.readOnly) return;
    if (dir > 0) node.stepUp();
    else node.stepDown();
    node.dispatchEvent(new Event('input', { bubbles: true }));
    node.focus();
  };
  return (
    <span className="ui3-numfield">
      {input}
      <NumberSteps disabled={rest.disabled || rest.readOnly} onUp={() => step(1)} onDown={() => step(-1)} />
    </span>
  );
}

// The up and down buttons of a number box. Shared by TextInput (native number) and NumberInput.
export function NumberSteps({ disabled, onUp, onDown }: { disabled?: boolean; onUp: () => void; onDown: () => void }) {
  return (
    <span className="ui3-numfield__steps">
      <button type="button" tabIndex={-1} className="ui3-numfield__step ui3-numfield__step--up" aria-label={t('Increase')} disabled={disabled} onClick={onUp}>
        <Icon name="chevron" size={10} />
      </button>
      <button type="button" tabIndex={-1} className="ui3-numfield__step ui3-numfield__step--down" aria-label={t('Decrease')} disabled={disabled} onClick={onDown}>
        <Icon name="chevron" size={10} />
      </button>
    </span>
  );
}

export interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  invalid?: boolean;
  ref?: Ref<HTMLTextAreaElement>;
}

export function TextArea({ invalid, className = '', ...rest }: TextAreaProps) {
  return <textarea className={`ui3-input ${className}`} aria-invalid={invalid || undefined} {...rest} />;
}
