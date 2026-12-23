import { useState, type ReactNode } from 'react';
import { api, errorText } from '../api';
import { Button } from '../kit';

type TestResult = { ok: boolean; message: string };

// The buttons under a saved connection: test it, and change it (children). The answer of the test shows below them.
// The server does the test and says what happened; a failed call shows as a failure line.
// `of` is the saved settings: when they are loaded again after a change, an old answer no longer counts and is dropped.
export function ConnectionTest({ of, path, label, disabled, children }: { of: unknown; path: string; label: string; disabled?: boolean; children?: ReactNode }) {
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<TestResult>();
  const [seen, setSeen] = useState(of);
  if (of !== seen) {
    setSeen(of);
    setResult(undefined);
  }

  async function run() {
    setBusy(true);
    setResult(undefined);
    try {
      setResult(await api<TestResult>('POST', path));
    } catch (err) {
      setResult({ ok: false, message: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button variant="secondary" busy={busy} disabled={disabled} onClick={run}>
          {label}
        </Button>
        {children}
      </div>
      {result && (
        <p role={result.ok ? 'status' : 'alert'} className={`mt-3 ${result.ok ? 'test-ok' : 'ui3-error-box'}`}>
          {result.message}
        </p>
      )}
    </>
  );
}
