import { Form, Link } from '@inertiajs/react';

import { box, button, field } from '../components/styles';

interface Props {
    /** since and recentCalls are only sent by a development build. */
    stored: { nearLimit: boolean; since?: string; recentCalls?: number } | null;
}

export default function Keys({ stored }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 py-10 text-[#1b1b18]">
            <main className="flex w-full max-w-md flex-col gap-4">
                <h1 className="text-lg font-medium">Your BCN key</h1>
                <Description />
                <Status stored={stored} />
                <Form action="/keys" method="post" resetOnSuccess className="flex flex-col gap-4">
                    {({ errors, processing, recentlySuccessful }) => (
                        <>
                            <label className="flex flex-col gap-1 text-sm">
                                {stored ? 'New key' : 'Key'}
                                <input
                                    className={field}
                                    type="password"
                                    name="bcnKey"
                                    autoComplete="new-password"
                                    required
                                />
                            </label>
                            {stored && (
                                <label className="flex gap-2 text-sm">
                                    <input type="checkbox" name="replace" value="true" required />
                                    Check here to confirm replacing the stored key.
                                </label>
                            )}
                            <button className={button} type="submit" disabled={processing}>
                                {processing ? 'Saving…' : 'Save key'}
                            </button>
                            <p className="min-h-5 text-sm" role="status">
                                {recentlySuccessful ? (
                                    'Saved.'
                                ) : (
                                    <span className="text-red-600">{errors.bcnKey ?? errors.replace}</span>
                                )}
                            </p>
                        </>
                    )}
                </Form>
                <Link href="/login" className="text-sm underline">
                    Back
                </Link>
            </main>
        </div>
    );
}

function External({ href, children }: { href: string; children: string }) {
    return (
        <a href={href} className="underline" target="_blank" rel="noreferrer">
            {children}
        </a>
    );
}

function Description() {
    return (
        <div className={box}>
            <p>
                The BCN API key entitles you to access the BCN API's services, and can be obtained at the{' '}
                <External href="https://www.bcn.cl/leychile/privado/admin/api/solicitud">BCN's API website</External>.
                Your API key personally identifies you with BCN's systems, and it must be kept secret and secure at all
                times. Any request made with it is made in the name of this key's owner, making them legally responsible
                for its misuse.
            </p>
            <p>
                This application will <strong>not</strong> be liable for any misuse of it, whilst keeping it as secure
                as possible.
            </p>
            <p>
                You can see your key, its terms and conditions of use, usage limits or issue a new one in{' '}
                <External href="https://www.bcn.cl/leychile/privado/admin/api">your admin panel</External>.
            </p>
            <p>
                This key is personal: it cannot be transferred or shared. If you suspect it has been exposed, tell the
                BCN without delay.
            </p>
            <p>Paste your API key below to continue.</p>
        </div>
    );
}

function Status({ stored }: Props) {
    if (!stored) {
        return <p className="text-sm text-[#706f6c]">No key is stored. API requests are refused until you add one.</p>;
    }

    return (
        <p className="text-sm text-[#706f6c]">
            A key is stored. It cannot be shown again.
            {stored.since && ` Stored since ${new Date(stored.since).toLocaleDateString()}.`}
            {stored.recentCalls !== undefined && ` Calls in the last 24 hours: ${stored.recentCalls}.`}
            {stored.nearLimit && <span className="text-red-600"> You may be close to its limit.</span>}
        </p>
    );
}
