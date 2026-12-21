import { useState } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { Icon, TextInput } from '../kit'
import type { TextInputProps } from '../kit/TextInput'
import { t } from '../i18n'

// A password box with an eye button that shows or hides what was typed, so a typing mistake is seen before it is sent.
// Shown as plain text, a phone keyboard must not change it: no first capital, no spelling fix.
export default function PasswordInput(props: Omit<TextInputProps, 'type'>) {
  const [show, setShow] = useState(false)
  return (
    <div className="ui3-input-icon">
      <Icon name="lock" size={16} />
      <TextInput autoCapitalize="none" autoCorrect="off" spellCheck={false} {...props} type={show ? 'text' : 'password'} />
      <button type="button" className="ui3-input-icon__toggle" onClick={() => setShow((s) => !s)} aria-label={show ? t('Hide password') : t('Show password')} aria-pressed={show}>
        {show ? <EyeOff size={16} aria-hidden="true" /> : <Eye size={16} aria-hidden="true" />}
      </button>
    </div>
  )
}
