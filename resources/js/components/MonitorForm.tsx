import { Form, Link } from '@inertiajs/react';

import type { Monitor } from '@/types/monitor';

interface Props {
    action: string;
    method: 'post' | 'put';
    monitor?: Monitor;
    submitLabel: string;
}

const inputClass = 'w-full rounded-md border border-[#1b1b18]/20 px-3 py-2 text-sm';
const labelClass = 'mb-1 block text-sm text-[#706f6c]';

export default function MonitorForm({ action, method, monitor, submitLabel }: Props) {
    return (
        <Form action={action} method={method}>
            {({ errors, processing }) => (
                <div className="flex flex-col gap-4">
                    <div>
                        <label htmlFor="name" className={labelClass}>
                            Name
                        </label>
                        <input
                            id="name"
                            type="text"
                            name="name"
                            required
                            autoFocus
                            defaultValue={monitor?.name}
                            className={inputClass}
                        />
                        {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                    </div>

                    <div>
                        <label htmlFor="target" className={labelClass}>
                            Target URL
                        </label>
                        <input
                            id="target"
                            type="url"
                            name="target"
                            required
                            placeholder="https://example.com"
                            defaultValue={monitor?.target}
                            className={inputClass}
                        />
                        {errors.target && <p className="mt-1 text-sm text-red-600">{errors.target}</p>}
                    </div>

                    <div className="grid grid-cols-3 gap-4">
                        <div>
                            <label htmlFor="interval_seconds" className={labelClass}>
                                Interval (s)
                            </label>
                            <input
                                id="interval_seconds"
                                type="number"
                                name="interval_seconds"
                                required
                                min={30}
                                defaultValue={monitor?.interval_seconds ?? 60}
                                className={inputClass}
                            />
                            {errors.interval_seconds && (
                                <p className="mt-1 text-sm text-red-600">{errors.interval_seconds}</p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="timeout_seconds" className={labelClass}>
                                Timeout (s)
                            </label>
                            <input
                                id="timeout_seconds"
                                type="number"
                                name="timeout_seconds"
                                required
                                min={1}
                                defaultValue={monitor?.timeout_seconds ?? 10}
                                className={inputClass}
                            />
                            {errors.timeout_seconds && (
                                <p className="mt-1 text-sm text-red-600">{errors.timeout_seconds}</p>
                            )}
                        </div>

                        <div>
                            <label htmlFor="expected_status" className={labelClass}>
                                Expected status
                            </label>
                            <input
                                id="expected_status"
                                type="number"
                                name="expected_status"
                                required
                                min={100}
                                max={599}
                                defaultValue={monitor?.expected_status ?? 200}
                                className={inputClass}
                            />
                            {errors.expected_status && (
                                <p className="mt-1 text-sm text-red-600">{errors.expected_status}</p>
                            )}
                        </div>
                    </div>

                    <div>
                        <label htmlFor="keyword" className={labelClass}>
                            Keyword (optional)
                        </label>
                        <input
                            id="keyword"
                            type="text"
                            name="keyword"
                            defaultValue={monitor?.keyword ?? ''}
                            className={inputClass}
                        />
                        {errors.keyword && <p className="mt-1 text-sm text-red-600">{errors.keyword}</p>}
                    </div>

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white disabled:opacity-50"
                        >
                            {submitLabel}
                        </button>
                        <Link href="/monitors" className="text-sm text-[#706f6c] underline">
                            Cancel
                        </Link>
                    </div>
                </div>
            )}
        </Form>
    );
}
