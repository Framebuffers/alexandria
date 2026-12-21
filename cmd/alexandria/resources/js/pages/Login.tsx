import { Form, Link } from '@inertiajs/react';

import { button, field } from '../components/styles';
import { useCooldown } from '../components/useCooldown';

interface Props {
    account: { name: string; email: string } | null;
    dev: boolean;
}

export default function Login({ account, dev }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <main className="flex w-full max-w-xs flex-col gap-4">
                {account ? <LoggedIn {...account} dev={dev} /> : <LoginForm />}
            </main>
        </div>
    );
}

function LoginForm() {
    const [wait, setWait] = useCooldown();
    const waiting = wait > 0;

    return (
        <>
            <h1 className="text-lg font-medium">Log in</h1>
            <Form
                action="/login"
                method="post"
                resetOnError={['password']}
                onError={(errors) => setWait(Number(errors.retryAfter ?? 0))}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <label className="flex flex-col gap-1 text-sm">
                            Email
                            <input
                                className={field}
                                type="email"
                                name="email"
                                pattern="[^@]+@[^@]+\.[^@.]{2,}"
                                title="An address with a domain ending, such as name@example.com"
                                autoComplete="username"
                                disabled={waiting}
                                required
                            />
                        </label>
                        <label className="flex flex-col gap-1 text-sm">
                            Password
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
                            {processing ? 'Logging in…' : 'Log in'}
                        </button>
                        <p className="min-h-10 text-sm" role="status">
                            {processing ? (
                                <span className="text-[#706f6c]">Opening your vault with your password…</span>
                            ) : waiting ? (
                                <span className="text-red-600">Too many login attempts. Try again in {wait} s.</span>
                            ) : (
                                // A finished cooldown leaves its error behind, so it is not shown again.
                                !errors.retryAfter && (
                                    <span className="text-red-600">{errors.email ?? errors.password}</span>
                                )
                            )}
                        </p>
                    </>
                )}
            </Form>
        </>
    );
}

function LoggedIn({ name, email, dev }: { name: string; email: string; dev: boolean }) {
    return (
        <>
            <h1 className="text-lg font-medium">Logged in</h1>
            <p className="text-sm text-[#706f6c]">
                {name} ({email}). Your vault is open for this browser session.
            </p>
            <Link href="/keys" className="text-sm underline">
                Your BCN key
            </Link>
            <Link href="/tokens" className="text-sm underline">
                API tokens
            </Link>
            {dev && (
                <>
                    <Link href="/usage" className="text-sm underline">
                        Usage
                    </Link>
                    <Link href="/try" className="text-sm underline">
                        Try the API
                    </Link>
                </>
            )}
            <Form action="/logout" method="post">
                {({ processing }) => (
                    <button className={button} type="submit" disabled={processing}>
                        {processing ? 'Logging out…' : 'Log out'}
                    </button>
                )}
            </Form>
        </>
    );
}
