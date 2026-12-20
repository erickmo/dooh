import Select from 'react-select';
import type { Option } from '../config/types';
import { t } from '../i18n'

// Standard select for the kit. Users can type to search. Use it for every choice list.
export interface SearchableSelectProps {
  id: string;
  options: Option[];
  value: string | string[] | null;
  onChange: (value: string | string[] | null) => void;
  multi?: boolean;
  clearable?: boolean;
  placeholder?: string;
  invalid?: boolean;
  disabled?: boolean;
}

export function SearchableSelect({ id, options, value, onChange, multi, clearable = true, placeholder = t('Choose or type to search…'), invalid, disabled }: SearchableSelectProps) {
  const byValue = new Map(options.map((o) => [o.value, o]));
  const selected = multi
    ? ((Array.isArray(value) ? value : []).map((v) => byValue.get(v)).filter(Boolean) as Option[])
    : (byValue.get(typeof value === 'string' ? value : '') ?? null);

  return (
    <Select
      inputId={id}
      classNamePrefix="ui3-select"
      className={invalid ? 'ui3-select--invalid' : undefined}
      options={options}
      value={selected}
      isMulti={multi}
      isClearable={clearable}
      isDisabled={disabled}
      placeholder={placeholder}
      noOptionsMessage={() => t('No matches')}
      menuPortalTarget={document.body}
      menuPosition="fixed"
      onChange={(v) => {
        if (multi) onChange(((v as readonly Option[]) ?? []).map((o) => o.value));
        else onChange((v as Option | null)?.value ?? null);
      }}
    />
  );
}
