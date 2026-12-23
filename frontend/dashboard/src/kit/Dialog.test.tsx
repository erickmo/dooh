// @vitest-environment jsdom
// Browser Back inside an open dialog. Typed text: the question shows and Back waits for the answer.
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { createMemoryRouter, RouterProvider, useSearchParams } from 'react-router';
import { afterEach, describe, expect, it } from 'vitest';
import { t } from '../i18n';
import { Dialog } from './Dialog';

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// jsdom's AbortSignal is not Node's, and Node's Request rejects it. The router builds a Request on every navigation.
// These tests never cancel a navigation, so the signal is dropped here.
const NativeRequest = globalThis.Request;
globalThis.Request = class extends NativeRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    super(input, init && { ...init, signal: undefined });
  }
} as typeof Request;

function Page() {
  const [search, setSearch] = useSearchParams();
  return (
    <>
      <p>Start page</p>
      <Dialog
        open={search.get('dialog') === 'a'}
        onClose={() => setSearch({}, { replace: true })}
        title="Edit name"
        footer={
          <button type="button" onClick={() => setSearch({}, { replace: true })}>
            Done
          </button>
        }
      >
        <input aria-label="Name" />
      </Dialog>
    </>
  );
}

let host: HTMLDivElement | undefined;
let root: Root | undefined;
let router: ReturnType<typeof createMemoryRouter>;

async function mount() {
  // Page at /, then the dialog's address /?dialog=a is the current step, so Back leaves the dialog.
  router = createMemoryRouter([{ path: '/', element: <Page /> }], {
    initialEntries: ['/', '/?dialog=a'],
    initialIndex: 1,
  });
  host = document.createElement('div');
  document.body.appendChild(host);
  root = createRoot(host);
  await act(async () => {
    root!.render(<RouterProvider router={router} />);
  });
}

function nameField(): HTMLInputElement | null {
  return document.querySelector('input[aria-label="Name"]');
}

function question(): Element | null {
  return document.querySelector('[role="alertdialog"]');
}

function buttonWithText(text: string): HTMLButtonElement {
  const found = Array.from(document.querySelectorAll('button')).find((b) => b.textContent === text);
  if (!found) throw new Error(`no button "${text}"`);
  return found;
}

async function typeInto(field: HTMLInputElement, value: string) {
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!;
    setValue.call(field, value);
    field.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

async function click(text: string) {
  await act(async () => {
    buttonWithText(text).click();
  });
}

async function back() {
  await act(async () => {
    await router.navigate(-1);
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
}

afterEach(async () => {
  await act(async () => {
    root?.unmount();
  });
  host?.remove();
  root = undefined;
  host = undefined;
});

describe('dialog and browser Back', () => {
  it('asks first when text was typed, keeps the dialog on Keep editing, and leaves on Discard', async () => {
    await mount();
    await typeInto(nameField()!, 'Budi');

    await back();
    expect(router.state.location.search).toBe('?dialog=a');
    expect(nameField()).not.toBeNull();
    expect(question()).not.toBeNull();

    await click(t('Keep editing'));
    expect(question()).toBeNull();
    expect(nameField()).not.toBeNull();

    await back();
    expect(question()).not.toBeNull();
    await click(t('Discard'));
    expect(router.state.location.pathname).toBe('/');
    expect(router.state.location.search).toBe('');
    expect(nameField()).toBeNull();
    expect(question()).toBeNull();
  });

  it('lets Back go on at once when nothing was typed', async () => {
    await mount();
    await back();
    expect(router.state.location.search).toBe('');
    expect(nameField()).toBeNull();
    expect(question()).toBeNull();
  });

  it('closes with no question when a save closes the dialog after typing', async () => {
    await mount();
    await typeInto(nameField()!, 'Budi');
    await click('Done');
    expect(router.state.location.search).toBe('');
    expect(nameField()).toBeNull();
    expect(question()).toBeNull();
  });

  it('Escape asks, a second Escape keeps the form, and Discard gives the page its scroll back', async () => {
    const escape = () => act(async () => void window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })));
    await mount();
    await typeInto(nameField()!, 'Budi');
    await escape();
    expect(question()).not.toBeNull();
    await escape();
    expect(question()).toBeNull();
    expect(nameField()!.value).toBe('Budi');
    await escape();
    await click(t('Discard'));
    expect(nameField()).toBeNull();
    expect(document.body.style.overflow).toBe('');
  });
});
