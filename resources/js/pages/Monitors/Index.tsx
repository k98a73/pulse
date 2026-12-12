import { Form, Link } from '@inertiajs/react';

import type { Monitor } from '@/types/monitor';

interface Props {
    monitors: Monitor[];
}

export default function Index({ monitors }: Props) {
    return (
        <div className="min-h-screen bg-white px-6 py-10 text-[#1b1b18]">
            <main className="mx-auto w-full max-w-3xl">
                <div className="mb-6 flex items-center justify-between">
                    <h1 className="text-lg font-medium">Monitors</h1>
                    <Link
                        href="/monitors/create"
                        className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white"
                    >
                        New monitor
                    </Link>
                </div>

                {monitors.length === 0 ? (
                    <p className="text-sm text-[#706f6c]">No monitors yet.</p>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {monitors.map((monitor) => (
                            <li
                                key={monitor.id}
                                className="flex items-center justify-between rounded-md border border-[#1b1b18]/20 px-4 py-3"
                            >
                                <div>
                                    <Link href={`/monitors/${monitor.id}`} className="text-sm font-medium underline">
                                        {monitor.name}
                                    </Link>
                                    <p className="mt-0.5 text-sm text-[#706f6c]">
                                        {monitor.target} · every {monitor.interval_seconds}s
                                        {monitor.is_paused && ' · paused'}
                                    </p>
                                </div>
                                <div className="flex items-center gap-2">
                                    <Link
                                        href={`/monitors/${monitor.id}/edit`}
                                        className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm"
                                    >
                                        Edit
                                    </Link>
                                    <Form
                                        action={`/monitors/${monitor.id}/pause`}
                                        method={monitor.is_paused ? 'delete' : 'post'}
                                    >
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
                                    <Form action={`/monitors/${monitor.id}`} method="delete">
                                        {({ processing }) => (
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                onClick={(e) => {
                                                    if (!confirm('Delete this monitor?')) e.preventDefault();
                                                }}
                                                className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm text-red-600 disabled:opacity-50"
                                            >
                                                Delete
                                            </button>
                                        )}
                                    </Form>
                                </div>
                            </li>
                        ))}
                    </ul>
                )}

                <Link href="/dashboard" className="mt-6 inline-block text-sm text-[#706f6c] underline">
                    Back to dashboard
                </Link>
            </main>
        </div>
    );
}
