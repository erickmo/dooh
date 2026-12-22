import { TextInput, type TextInputProps } from '../kit/TextInput';

// Rupiah amount box: shows dots between thousands (150000 shows as 150.000), as Indonesians write it.
// It is a text box, not a number box, because a number box cannot show the dots. The value stays a plain number.

// Shows the number with dots. Zero or less shows an empty box, so a cleared box is not stuck at "0".
export function formatMoney(n: number): string {
  return n > 0 ? String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.') : '';
}

// Reads the digits back out of the text. Dots and other signs are dropped. No digits means 0.
export function parseMoney(text: string): number {
  const digits = text.replace(/\D/g, '');
  return digits ? Number(digits) : 0;
}

type MoneyInputProps = Omit<TextInputProps, 'value' | 'onChange' | 'type'> & {
  value: number;
  onChange: (n: number) => void;
};

export default function MoneyInput({ value, onChange, ...rest }: MoneyInputProps) {
  return (
    <TextInput
      {...rest}
      type="text"
      inputMode="numeric"
      autoComplete="off"
      value={formatMoney(value)}
      onChange={(e) => onChange(parseMoney(e.target.value))}
    />
  );
}
