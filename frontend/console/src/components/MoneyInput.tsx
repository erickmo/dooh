import { NumberInput, type NumberInputProps } from '../kit/NumberInput';

// Rupiah amount box: dots between thousands (150000 shows as 150.000), as Indonesians write it.
// The value stays a plain number. Zero shows an empty box, so a cleared box is not stuck at "0".
// No stepper: one rupiah is too small a step.
type MoneyInputProps = Omit<NumberInputProps, 'value' | 'onChange' | 'stepper' | 'group' | 'decimals'> & {
  value: number;
  onChange: (n: number) => void;
};

export default function MoneyInput({ value, onChange, ...rest }: MoneyInputProps) {
  return <NumberInput {...rest} stepper={false} value={value > 0 ? String(value) : ''} onChange={(v) => onChange(Number(v) || 0)} />;
}
