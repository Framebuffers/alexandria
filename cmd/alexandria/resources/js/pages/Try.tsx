import { Link } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';

import { button, field } from '../components/styles';

const examples = [
    '/api/v1/bcn/laws?query=prueba',
    '/api/v1/bcn/laws/list/latest?cantidad=5',
    '/api/v1/bcn/laws/list/categories',
    '/api/v1/bcn/laws/1087285',
    '/api/v1/catalog/norms?q=',
    '/api/v1/catalog/norms?type=ley&from=2020-01-01',
    '/api/v1/catalog/norms/1087285',
    '/api/v1/bcn/laws/1087285/summary',
    '/api/v1/bcn/laws/1087285/tree',
    '/api/v1/bcn/laws/1087285/export/json',
    '/api/v1/bcn/laws/1087285/export/pdf',
];

/** Enough to read; a whole law would freeze the page. */
const shownLimit = 100_000;

interface Result {
    status: string;
    headers: [string, string][];
    body: string;
    download: { url: string; name: string };
}

async function call(path: string, token: string): Promise<Result> {
    // The token goes to this app's API and nowhere else.
    const url = new URL(path, window.location.origin);
    if (url.origin !== window.location.origin || !url.pathname.startsWith('/api/v1/')) {
        throw new Error('The path must start with /api/v1/.');
    }

    const response = await fetch(url, {
        headers: { Authorization: `Bearer ${token}`, Accept: 'application/json' },
        credentials: 'omit',
        redirect: 'error',
    });
    const blob = await response.blob();
    const type = response.headers.get('content-type') ?? '';

    let body = `${blob.size} bytes of ${type}. Use the download link.`;
    if (/json|text|xml/.test(type)) {
        body = await blob.text();
        if (type.includes('json')) {
            try {
                body = JSON.stringify(JSON.parse(body), null, 2);
            } catch {
                // Shown as it arrived.
            }
        }
        if (body.length > shownLimit) {
            body = `${body.slice(0, shownLimit)}\n… cut. Use the download link for the rest.`;
        }
    }

    return {
        status: `${response.status} ${response.statusText}`,
        headers: [...response.headers].filter(([name]) => /^(x-bcn|content-type|retry-after)/.test(name)),
        body,
        download: { url: URL.createObjectURL(blob), name: url.pathname.split('/').pop() || 'response' },
    };
}

export default function Try() {
    const [token, setToken] = useState('');
    const [path, setPath] = useState(examples[0]);
    const [result, setResult] = useState<Result | null>(null);
    const [error, setError] = useState('');
    const [sending, setSending] = useState(false);

    async function send(event: FormEvent) {
        event.preventDefault();
        if (result) {
            URL.revokeObjectURL(result.download.url);
        }
        setResult(null);
        setError('');
        setSending(true);
        try {
            setResult(await call(path.trim(), token.trim()));
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : 'The request failed.');
        }
        setSending(false);
    }

    return (
        <div className="flex min-h-screen justify-center bg-white px-6 py-10 text-[#1b1b18]">
            <main className="flex w-full max-w-3xl flex-col gap-4">
                <h1 className="text-lg font-medium">Try the API</h1>
                <p className="text-sm text-[#706f6c]">
                    Paste your API token (not your BCN API key) below, and type a path to test the API. Each path must
                    start with: <code>/api/v1/</code>. The result of each request will be displayed below.
                </p>
                <p className="text-sm text-[#706f6c]">
                    Source of results: Ley Chile - Biblioteca del Congreso Nacional. If you reuse them, cite it with the
                    retrieval date shown in <code>x-bcn-retrieved-at</code>.
                </p>
                <form onSubmit={send} className="flex flex-col gap-4">
                    <label className="flex flex-col gap-1 text-sm">
                        Token
                        <input
                            className={field}
                            type="password"
                            value={token}
                            onChange={(event) => setToken(event.target.value)}
                            autoComplete="off"
                            required
                        />
                    </label>
                    <label className="flex flex-col gap-1 text-sm">
                        Path
                        <input
                            className={field}
                            list="examples"
                            value={path}
                            onChange={(event) => setPath(event.target.value)}
                            required
                        />
                        <datalist id="examples">
                            {examples.map((example) => (
                                <option key={example} value={example} />
                            ))}
                        </datalist>
                    </label>
                    <button className={button} type="submit" disabled={sending}>
                        {sending ? 'Sending…' : 'Send GET request'}
                    </button>
                </form>
                {error && (
                    <p className="text-sm text-red-600" role="alert">
                        {error}
                    </p>
                )}
                {result && (
                    <section className="flex flex-col gap-2 text-sm">
                        <p className="font-medium">{result.status}</p>
                        {result.headers.map(([name, value]) => (
                            <p key={name} className="break-all text-[#706f6c]">
                                {name}: {value}
                            </p>
                        ))}
                        <a href={result.download.url} download={result.download.name} className="underline">
                            Download
                        </a>
                        <pre className="max-h-[60vh] overflow-auto rounded bg-[#1b1b18]/5 p-3 text-xs">
                            {result.body}
                        </pre>
                    </section>
                )}
                <Link href="/login" className="text-sm underline">
                    Back
                </Link>
            </main>
        </div>
    );
}
