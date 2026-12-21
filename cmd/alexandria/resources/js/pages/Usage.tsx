import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { box } from '../components/styles';

interface Props {
    days: { day: string; calls: number }[];
    requests: {
        id: number;
        token: string;
        route: string;
        normId: number | null;
        status: number;
        durationMs: number;
        createdAt: string;
    }[];
}

export default function Usage({ days, requests }: Props) {
    return (
        <div className="flex min-h-screen justify-center bg-white px-6 py-10 text-[#1b1b18]">
            <main className="flex w-full max-w-3xl flex-col gap-6">
                <h1 className="text-lg font-medium">Usage</h1>
                <div className={box}>
                    <p>
                        How often your BCN API key was used, and the latest requests made with your tokens. Search text
                        and other query values are not recorded.
                    </p>
                    <p>
                        Days are calendar days in Santiago, Chile. The BCN limits each key to 500 requests in 24 hours.
                    </p>
                </div>

                <section className="flex flex-col gap-2">
                    <h2 className="font-medium">Calls to BCN per day</h2>
                    {days.length === 0 ? (
                        <Empty>No calls yet.</Empty>
                    ) : (
                        <Table headings={['Day', 'Calls']}>
                            {days.map(({ day, calls }) => (
                                <tr key={day}>
                                    <Cell>{day}</Cell>
                                    <Cell>{calls}</Cell>
                                </tr>
                            ))}
                        </Table>
                    )}
                </section>

                <section className="flex flex-col gap-2">
                    <h2 className="font-medium">Latest requests</h2>
                    {requests.length === 0 ? (
                        <Empty>No requests yet.</Empty>
                    ) : (
                        <Table headings={['When', 'Token', 'Route', 'Law', 'Status', 'Time']}>
                            {requests.map((request) => (
                                <tr key={request.id}>
                                    <Cell>{new Date(request.createdAt).toLocaleString()}</Cell>
                                    <Cell>{request.token}</Cell>
                                    <Cell>{request.route}</Cell>
                                    <Cell>{request.normId}</Cell>
                                    <Cell>{request.status}</Cell>
                                    <Cell>{request.durationMs} ms</Cell>
                                </tr>
                            ))}
                        </Table>
                    )}
                </section>

                <Link href="/login" className="text-sm underline">
                    Back
                </Link>
            </main>
        </div>
    );
}

function Empty({ children }: { children: ReactNode }) {
    return <p className="text-sm text-[#706f6c]">{children}</p>;
}

function Table({ headings, children }: { headings: string[]; children: ReactNode }) {
    return (
        <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
                <thead>
                    <tr>
                        {headings.map((heading) => (
                            <th key={heading} className="py-1 pr-4 font-medium">
                                {heading}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>{children}</tbody>
            </table>
        </div>
    );
}

function Cell({ children }: { children: ReactNode }) {
    return <td className="border-t border-[#1b1b18]/10 py-1 pr-4 align-top break-all">{children}</td>;
}
