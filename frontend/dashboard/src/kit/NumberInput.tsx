import { useLayoutEffect, useRef, useState, type ChangeEvent, type InputHTMLAttributes, type KeyboardEvent } from 'react';
import { t } from '../i18n';
import { NumberSteps, TextInput } from './TextInput';

// A number box that shows dots between thousands (150.000) and a comma before decimals (12,5).
// It is a text box, because a number box cannot show dots. The caller gets a plain value instead:
// digits, with "." before decimals ('150000', '12.5'), or '' when the box is empty.

// Plain value to the text the user sees.
export function formatNumber(plain: string, group: boolean): string {
  const [whole = '', frac] = plain.split('.');
  const shown = group ? whole.replace(/\B(?=(\d{3})+(?!\d))/g, '.') : whole;
  return frac === undefined ? shown : `${shown},${frac}`;
}

// Text the user typed to the plain value. Dots are thousand marks and are dropped. The first comma is the decimal sign.
// A whole-number box has no decimal sign, so it reads every digit: 1,500,000 is 1500000. Only pasted cents
// (1.500.000,00 or 1,500,000.00) are cut off, so they do not make the number a hundred times bigger.
export function readNumber(text: string, decimals: number): string {
  if (decimals === 0) return text.trim().replace(/(,\d{2}|(,\d{3})\.\d{2})$/, '$2').replace(/\D/g, '');
  const [whole = '', ...rest] = text.replace(/\./g, '').split(',');
  const int = whole.replace(/\D/g, '');
  if (rest.length === 0) return int;
  const frac = rest.join('').replace(/\D/g, '').slice(0, decimals);
  if (!int && !frac) return '';
  return `${int}.${frac}`; // "12." while the decimal part is still being typed
}

// True when the marks in a price do not fit "dot for thousands, comma for decimals", so a guess could save a wrong price:
// 65.50 (dot as decimal sign) or 65,000 (comma as thousand mark). A dot at the end is fine: 65.000 is still being typed.
export function isUnclear(text: string, decimals: number): boolean {
  const [whole, ...rest] = text.replace(/[^\d.,]/g, '').split(',');
  const dotsOk = !whole.includes('.') || /^\d{1,3}(\.\d{3})+$/.test(whole) || (rest.length === 0 && /^\d{1,3}(\.\d{3})*\.$/.test(whole));
  return !dotsOk || rest.join(',').length > decimals;
}

// The caret goes after the same number of digits and commas, so it does not jump when dots are added or removed.
function caretAfter(text: string, count: number): number {
  if (count === 0) return 0;
  let seen = 0;
  for (let i = 0; i < text.length; i++) {
    if (/[\d,]/.test(text[i]) && ++seen === count) return i + 1;
  }
  return text.length;
}

export interface NumberInputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'value' | 'onChange' | 'type' | 'inputMode' | 'min' | 'max' | 'step' | 'size'> {
  value: string | number;
  onChange: (plain: string) => void;
  size?: 'default' | 'small';
  invalid?: boolean;
  group?: boolean; // dots between thousands, default true
  decimals?: number; // digits allowed after the comma, default 0
  stepper?: boolean; // up and down buttons, default true
  min?: number;
  max?: number;
  step?: number; // default 1
}

export function NumberInput({ value, onChange, size, invalid, group = true, decimals = 0, stepper = true, min, max, step = 1, disabled, readOnly, onKeyDown, ...rest }: NumberInputProps) {
  const box = useRef<HTMLInputElement | null>(null);
  const caret = useRef<number | null>(null);
  const plain = String(value);
  // Price boxes only: the text as typed while its marks are not settled (a dot just typed, or an unclear price). It is shown
  // as it is, not regrouped, so 65.50 never turns into 6.550. It counts only while the caller still holds the value it gave.
  const [draft, setDraft] = useState<{ text: string; plain: string } | null>(null);
  const asTyped = draft && draft.plain === plain ? draft.text : null;
  const shown = asTyped ?? formatNumber(plain, group);

  // An unclear price makes the box invalid. The form reads validationMessage before it saves.
  useLayoutEffect(() => {
    box.current?.setCustomValidity(asTyped !== null && isUnclear(asTyped, decimals) ? t('Use a dot for thousands and a comma for decimals, for example 65.000 or 65,50.') : '');
  });

  // After a change, put the caret back where the user typed, once the new text is shown.
  useLayoutEffect(() => {
    const node = box.current;
    if (node && caret.current !== null && document.activeElement === node) {
      const pos = caretAfter(shown, caret.current);
      node.setSelectionRange(pos, pos);
    }
    caret.current = null;
  });

  const onType = (e: ChangeEvent<HTMLInputElement>) => {
    const node = e.target;
    const text = node.value;
    const next = readNumber(text, decimals);
    if (decimals > 0) {
      const dots = (s: string) => s.split('.').length;
      const dotTyped = dots(text) > dots(shown) && text.replace(/\D/g, '') === shown.replace(/\D/g, '');
      const pasted = /Paste|Drop/.test((e.nativeEvent as InputEvent).inputType ?? '');
      const unclear = isUnclear(text, decimals);
      const tooLong = isUnclear(text.replace(/\./g, ''), decimals);
      // Deleting a digit from 1.500 leaves 1.50. That is not a typed dot, so it is regrouped to 150 as usual.
      if (asTyped !== null ? unclear || text.endsWith('.') : dotTyped || tooLong || (pasted && unclear)) {
        // the caller gets an empty value for an unclear price, so a guess can never be saved, even if this box is taken away
        const safe = unclear ? '' : next;
        setDraft({ text, plain: safe });
        onChange(safe);
        return;
      }
      setDraft(null);
    }
    caret.current = text.slice(0, node.selectionStart ?? text.length).replace(decimals > 0 ? /[^\d,]/g : /\D/g, '').length;
    onChange(next);
  };

  // An empty box goes to min first. The result stays inside min and max.
  const stepBy = (dir: 1 | -1) => {
    if (disabled || readOnly) return;
    const current = plain === '' ? undefined : Number(plain);
    let next = current === undefined ? (min ?? 0) : current + dir * step;
    if (min !== undefined) next = Math.max(min, next);
    if (max !== undefined) next = Math.min(max, next);
    onChange(String(Number(next.toFixed(decimals))));
    box.current?.focus();
  };

  const onKey = (e: KeyboardEvent<HTMLInputElement>) => {
    onKeyDown?.(e);
    if (!stepper || e.defaultPrevented) return;
    if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
      e.preventDefault();
      stepBy(e.key === 'ArrowUp' ? 1 : -1);
    }
  };

  const input = (
    <TextInput
      {...rest}
      ref={box}
      type="text"
      size={size}
      invalid={invalid}
      inputMode={decimals > 0 ? 'decimal' : 'numeric'}
      autoComplete="off"
      disabled={disabled}
      readOnly={readOnly}
      value={shown}
      onChange={onType}
      onKeyDown={onKey}
      role={stepper ? 'spinbutton' : undefined}
      aria-valuenow={stepper && plain !== '' ? Number(plain) : undefined}
      aria-valuemin={stepper ? min : undefined}
      aria-valuemax={stepper ? max : undefined}
    />
  );
  if (!stepper) return input;
  return (
    <span className="ui3-numfield">
      {input}
      <NumberSteps disabled={disabled || readOnly} onUp={() => stepBy(1)} onDown={() => stepBy(-1)} />
    </span>
  );
}
