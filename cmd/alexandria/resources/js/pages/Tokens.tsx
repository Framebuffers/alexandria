import { Form, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { box, button, field } from '../components/styles';
import { useCooldown } from '../components/useCooldown';

interface Token {
    id: number;
    name: string;
    scopes: string[];
    expiresAt: string | null;
    lastUsedAt: string | null;
}

interface Props {
    tokens: Token[];
    scopes: string[];
    /** The token just made. It is sent once. */
    issued: string;
}

const date = (value: string) => new Date(value).toLocaleDateString();

export default function Tokens({ tokens, scopes, issued }: Props) {
    const [shown, setShown] = useState('');

    // Inertia keeps a page's props in the browser's history, so the token is moved out of them: going
    // back to this page does not show it again.
    useEffect(() => {
        if (issued) {
            setShown(issued);
            router.replaceProp('issued', '');
        }
    }, [issued]);

    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 py-10 text-[#1b1b18]">
            <main className="flex w-full max-w-sm flex-col gap-6">
                <h1 className="text-lg font-medium">API tokens</h1>
                <div className={box}>
                    <p>
                        These tokens are used internally to authenticate and authorise the access to the live BCN API
                        keys. You can create several of them, with different names and permission levels. Each request
                        to the BCN needs to be authenticated with an API token before being processed.
                    </p>
                    <p>
                        When creating a token, it will be shown only <strong>once.</strong> Keep this token in a safe
                        place and never share it with anyone else.
                    </p>
                </div>
                {shown && (
                    <div className="flex flex-col gap-1 text-sm" role="status">
                        Copy the token now. It cannot be shown again.
                        <code className="rounded bg-[#1b1b18]/5 p-2 break-all select-all">{shown}</code>
                    </div>
                )}
                <List tokens={tokens} />
                <NewToken tokens={tokens} scopes={scopes} />
                <Link href="/login" className="text-sm underline">
                    Back
                </Link>
            </main>
        </div>
    );
}

function List({ tokens }: { tokens: Token[] }) {
    if (tokens.length === 0) {
        return <p className="text-sm text-[#706f6c]">You have no tokens.</p>;
    }

    return (
        <ul className="flex flex-col gap-3">
            {tokens.map((token) => (
                <li key={token.id} className="flex items-start justify-between gap-3 text-sm">
                    <div>
                        <p className="font-medium break-all">{token.name}</p>
                        <p className="text-[#706f6c]">
                            {token.scopes.join(', ')}. {token.expiresAt ? `Ends ${date(token.expiresAt)}` : 'No end'}.{' '}
                            {token.lastUsedAt ? `Last used ${date(token.lastUsedAt)}` : 'Never used'}.
                        </p>
                    </div>
                    <Form
                        action={`/tokens/${token.id}`}
                        method="delete"
                        onBefore={() => confirm(`Revoke "${token.name}"? Programs that use it stop working.`)}
                    >
                        {({ processing }) => (
                            <button className="text-red-600 underline disabled:opacity-50" disabled={processing}>
                                Revoke
                            </button>
                        )}
                    </Form>
                </li>
            ))}
        </ul>
    );
}

function NewToken({ tokens, scopes }: { tokens: Token[]; scopes: string[] }) {
    const [name, setName] = useState('');
    const taken = tokens.some((token) => token.name === name.trim());
    const [wait, setWait] = useCooldown();
    const waiting = wait > 0;

    return (
        <Form
            action="/tokens"
            method="post"
            resetOnSuccess
            resetOnError={['password']}
            onError={(errors) => setWait(Number(errors.retryAfter ?? 0))}
            onSuccess={() => setName('')}
            className="flex flex-col gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <label className="flex flex-col gap-1 text-sm">
                        New token name
                        <input
                            className={field}
                            name="name"
                            value={name}
                            onChange={(event) => setName(event.target.value)}
                            maxLength={100}
                            required
                        />
                    </label>
                    <fieldset className="flex flex-col gap-1 text-sm">
                        <legend>What it may do</legend>
                        {scopes.map((scope) => (
                            <label key={scope} className="flex gap-2">
                                <input
                                    type="checkbox"
                                    name="scopes[]"
                                    value={scope}
                                    defaultChecked={scope === 'laws:read'}
                                />
                                {scope}
                            </label>
                        ))}
                    </fieldset>
                    <label className="flex flex-col gap-1 text-sm">
                        Lasts
                        <select className={field} name="days" defaultValue="90">
                            <option value="30">30 days</option>
                            <option value="90">90 days</option>
                            <option value="365">1 year</option>
                            <option value="0">No end</option>
                        </select>
                    </label>
                    {taken && (
                        <label className="flex gap-2 text-sm">
                            <input type="checkbox" name="replace" value="true" required />
                            Replace the token with this name
                        </label>
                    )}
                    <label className="flex flex-col gap-1 text-sm">
                        Enter your password to create a new API token.
                        <input
                            className={field}
                            type="password"
                            name="password"
                            autoComplete="current-password"
                            disabled={waiting}
                            required
                        />
                    </label>
                    <button className={button} type="submit" disabled={processing || waiting}>
                        {processing ? 'Issuing…' : 'Issue token'}
                    </button>
                    <p className="min-h-5 text-sm text-red-600" role="status">
                        {waiting
                            ? `Too many attempts. Try again in ${wait} s.`
                            : // A finished cooldown leaves its error behind, so it is not shown again.
                              !errors.retryAfter &&
                              (errors.name ?? errors.scopes ?? errors.days ?? errors.replace ?? errors.password)}
                    </p>
                </>
            )}
        </Form>
    );
}
