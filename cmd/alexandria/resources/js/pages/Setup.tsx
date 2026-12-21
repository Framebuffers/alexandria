import { Form } from '@inertiajs/react';

import { box, button, field } from '../components/styles';

export default function Setup({ minPasswordLength }: { minPasswordLength: number }) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 py-10 text-[#1b1b18]">
            <main className="flex w-full max-w-sm flex-col gap-4">
                <h1 className="text-lg font-medium">Create your account</h1>
                <div className={box}>
                    <p>
                        This is the first run: the account you create here owns this application. Your password protects
                        your BCN API key, and it <strong>cannot</strong> be recovered if you forget it.
                    </p>
                </div>
                <Form
                    action="/setup"
                    method="post"
                    resetOnError={['password', 'passwordConfirmation']}
                    className="flex flex-col gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Name" name="name" autoComplete="name" error={errors.name} />
                            <Field
                                label="Email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                error={errors.email}
                            />
                            <Field
                                label={`Password (at least ${minPasswordLength} characters)`}
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                minLength={minPasswordLength}
                                error={errors.password}
                            />
                            <Field
                                label="Repeat the password"
                                name="passwordConfirmation"
                                type="password"
                                autoComplete="new-password"
                                error={errors.passwordConfirmation}
                            />
                            <Field
                                label="BCN API key"
                                name="bcnKey"
                                type="password"
                                autoComplete="off"
                                error={errors.bcnKey}
                            />
                            <button className={button} type="submit" disabled={processing}>
                                {processing ? 'Creating your vault…' : 'Create account'}
                            </button>
                        </>
                    )}
                </Form>
            </main>
        </div>
    );
}

interface FieldProps {
    label: string;
    name: string;
    type?: string;
    autoComplete: string;
    minLength?: number;
    error?: string;
}

function Field({ label, error, ...input }: FieldProps) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            {label}
            <input className={field} required {...input} />
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}
