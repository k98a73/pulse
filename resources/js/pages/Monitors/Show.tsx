import { Form, Link } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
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
        ['Next check', monitor.next_check_at ? new Date(monitor.next_check_at).toLocaleString() : '—'],
    ];

    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <div className="mb-6 flex items-center justify-between">
                    <div className="flex items-center gap-2">
                        <h1 className="text-lg font-medium">{monitor.name}</h1>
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
                                <div key={label} className="flex justify-between text-sm">
                                    <dt className="text-muted-foreground">{label}</dt>
                                    <dd>{value}</dd>
                                </div>
                            ))}
                        </dl>
                        <Separator className="my-3" />
                        <div className="flex justify-between text-sm">
                            <span className="text-muted-foreground">Status</span>
                            <span>{monitor.is_paused ? 'Paused' : 'Active'}</span>
                        </div>
                    </CardContent>
                </Card>

                <Button variant="link" render={<Link href="/monitors" />} className="mt-6 px-0">
                    Back to monitors
                </Button>
            </main>
        </div>
    );
}
