import { Form, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { monitorStatus } from '@/lib/monitor-status';
import type { Check } from '@/types/check';
import type { Monitor } from '@/types/monitor';

interface Props {
    monitor: Monitor;
    checks: Check[];
}

function typeLabel(type: string): string {
    if (type === 'tcp') return 'TCP port';
    if (type === 'ssl') return 'SSL certificate';

    return 'HTTP(S)';
}

export default function Show({ monitor, checks }: Props) {
    const rows: [string, string][] = [
        ['Type', typeLabel(monitor.type)],
        ['Target', monitor.target],
        ['Interval', `${monitor.interval_seconds}s`],
        ['Timeout', `${monitor.timeout_seconds}s`],
        ...(monitor.type === 'ssl'
            ? ([
                  [
                      'Certificate expires',
                      monitor.ssl_expires_at ? new Date(monitor.ssl_expires_at).toLocaleString() : '—',
                  ],
              ] as [string, string][])
            : monitor.type === 'tcp'
              ? []
              : ([
                    ['Expected status', String(monitor.expected_status)],
                    ['Keyword', monitor.keyword ?? '—'],
                ] as [string, string][])),
        ['Next check', monitor.next_check_at ? new Date(monitor.next_check_at).toLocaleString() : '—'],
    ];

    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                        <h1 className="text-lg font-medium break-words">{monitor.name}</h1>
                        <Badge variant={monitor.is_paused ? 'secondary' : 'default'}>
                            {monitor.is_paused ? 'Paused' : 'Active'}
                        </Badge>
                    </div>
                    <div className="flex items-center gap-2">
                        <Button variant="outline" render={<Link href={`/monitors/${monitor.id}/edit`} />}>
                            Edit
                        </Button>
                        <Form action={`/monitors/${monitor.id}/pause`} method={monitor.is_paused ? 'delete' : 'post'}>
                            {({ processing }) => (
                                <Button type="submit" variant="outline" disabled={processing}>
                                    {monitor.is_paused ? 'Resume' : 'Pause'}
                                </Button>
                            )}
                        </Form>
                    </div>
                </div>

                <Card>
                    <CardContent>
                        <dl className="flex flex-col gap-3">
                            {rows.map(([label, value]) => (
                                <div key={label} className="flex justify-between gap-4 text-sm">
                                    <dt className="shrink-0 text-muted-foreground">{label}</dt>
                                    <dd className="min-w-0 text-right break-all">{value}</dd>
                                </div>
                            ))}
                        </dl>
                        <Separator className="my-3" />
                        <div className="flex justify-between text-sm">
                            <span className="text-muted-foreground">Status</span>
                            <span>{monitorStatus(monitor, checks[0])}</span>
                        </div>
                        {monitor.open_incident && (
                            <div className="mt-3 flex justify-between text-sm">
                                <span className="text-muted-foreground">Incident started</span>
                                <span>{new Date(monitor.open_incident.started_at).toLocaleString()}</span>
                            </div>
                        )}
                    </CardContent>
                </Card>

                <h2 className="mt-6 mb-2 text-sm font-medium text-muted-foreground">Recent checks</h2>
                <Card>
                    <CardContent>
                        {checks.length === 0 ? (
                            <p className="text-sm text-muted-foreground">No checks yet.</p>
                        ) : (
                            <ul className="flex flex-col gap-3">
                                {checks.map((check) => (
                                    <li key={check.id} className="flex flex-col gap-1 text-sm">
                                        <div className="flex items-center justify-between gap-4">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <Badge variant={check.ok ? 'default' : 'destructive'}>
                                                    {check.ok ? 'OK' : 'Failed'}
                                                </Badge>
                                                <span>{check.status_code ?? '—'}</span>
                                                <span className="text-muted-foreground">{check.latency_ms}ms</span>
                                            </div>
                                            <span className="text-muted-foreground">
                                                {new Date(check.checked_at).toLocaleString()}
                                            </span>
                                        </div>
                                        {check.error && <p className="break-words text-destructive">{check.error}</p>}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </CardContent>
                </Card>

                <Button variant="link" render={<Link href="/monitors" />} className="mt-6 px-0">
                    Back to monitors
                </Button>
            </main>
        </div>
    );
}
