import { useState } from 'react';
import { useNavigate } from 'react-router';
import { t } from '../i18n';
import { Icon } from './Icon';

// "Jump to page" in the top bar: type a page name, press Enter to open the first match. The pages come from the menu config.
export function JumpSearch({ pages }: { pages: { label: string; to: string }[] }) {
  const navigate = useNavigate();
  const [query, setQuery] = useState('');
  const q = query.trim().toLowerCase();
  const matches = q ? pages.filter((p) => p.label.toLowerCase().includes(q)) : [];

  function jump(to: string) {
    setQuery('');
    navigate(to);
  }

  return (
    <div className="ui3-jump">
      <label className="ui3-topsearch">
        <Icon name="search" size={14} />
        <span className="ui3-sr-only">{t('Jump to page')}</span>
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && matches[0]) jump(matches[0].to);
            if (e.key === 'Escape') setQuery('');
          }}
          placeholder={t('Jump to page')}
        />
      </label>
      {matches.length > 0 && (
        <ul className="ui3-user__menu" role="menu">
          {matches.map((p) => (
            <li key={p.to}>
              <button type="button" role="menuitem" onClick={() => jump(p.to)}>
                {p.label}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
