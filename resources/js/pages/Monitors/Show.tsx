import { Form, Link } from '@inertiajs/react';

import type { Monitor } from '@/types/monitor';

interface Props {
    monitor: Monitor;
}

export default function Show({ monitor }: Props) {
    const rows: [string, string][] = [
        ['Target', monitor.target],
        ['Interval', `${monitor.interval_seconds}s`],
        ['Timeout', `${monitor.timeout_seconds}s`],
        ['Expected status', String(monitor.expected_status)],
        ['Keyword', monitor.keyword ?? '—'],
        ['Status', monitor.is_paused ? 'Paused' : 'Active'],
        ['Next check', monitor.next_check_at ? new Date(monitor.next_check_at).toLocaleString() : '—'],
    ];

    return (
        <div className="min-h-screen bg-white px-6 py-10 text-[#1b1b18]">
            <main className="mx-auto w-full max-w-3xl">
                <div className="mb-6 flex items-center justify-between">
                    <h1 className="text-lg font-medium">{monitor.name}</h1>
                    <div className="flex items-center gap-2">
                        <Link
                            href={`/monitors/${monitor.id}/edit`}
                            className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm"
                        >
                            Edit
                        </Link>
                        <Form action={`/monitors/${monitor.id}/pause`} method={monitor.is_paused ? 'delete' : 'post'}>
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm disabled:opacity-50"
                                >
                                    {monitor.is_paused ? 'Resume' : 'Pause'}
                                </button>
                            )}
                        </Form>
                    </div>
                </div>

                <dl className="flex flex-col gap-3 rounded-md border border-[#1b1b18]/20 px-4 py-3">
                    {rows.map(([label, value]) => (
                        <div key={label} className="flex justify-between text-sm">
                            <dt className="text-[#706f6c]">{label}</dt>
                            <dd>{value}</dd>
                        </div>
                    ))}
                </dl>

                <Link href="/monitors" className="mt-6 inline-block text-sm text-[#706f6c] underline">
                    Back to monitors
                </Link>
            </main>
        </div>
    );
}
