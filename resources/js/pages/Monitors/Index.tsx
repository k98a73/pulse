import { Form, Link, router } from '@inertiajs/react';

import {
    AlertDialog,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogTrigger,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { monitorStatus, type MonitorStatus } from '@/lib/monitor-status';
import type { Monitor } from '@/types/monitor';

interface Props {
    monitors: Monitor[];
}

const statusVariants = {
    Up: 'default',
    Down: 'destructive',
    Failing: 'outline',
    Paused: 'secondary',
    'Not checked yet': 'outline',
} as const;

function StatusBadge({ status }: { status: MonitorStatus }) {
    return <Badge variant={statusVariants[status]}>{status}</Badge>;
}

export default function Index({ monitors }: Props) {
    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <div className="mb-6 flex items-center justify-between">
                    <h1 className="text-lg font-medium">Monitors</h1>
                    <div className="flex gap-2">
                        <Button variant="outline" render={<Link href="/notification-channels" />}>
                            Notifications
                        </Button>
                        <Button render={<Link href="/monitors/create" />}>New monitor</Button>
                    </div>
                </div>

                {monitors.length === 0 ? (
                    <Empty className="border">
                        <EmptyHeader>
                            <EmptyTitle>No monitors yet</EmptyTitle>
                            <EmptyDescription>Create your first monitor to start checking uptime.</EmptyDescription>
                        </EmptyHeader>
                    </Empty>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {monitors.map((monitor) => (
                            <li key={monitor.id}>
                                <Card>
                                    <CardContent className="flex flex-wrap items-center justify-between gap-3">
                                        <div className="min-w-0 flex-1 basis-48">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <Link
                                                    href={`/monitors/${monitor.id}`}
                                                    className="text-sm font-medium break-words underline"
                                                >
                                                    {monitor.name}
                                                </Link>
                                                <StatusBadge status={monitorStatus(monitor, monitor.latest_check)} />
                                            </div>
                                            <p className="mt-0.5 text-sm break-all text-muted-foreground">
                                                {monitor.target} · every {monitor.interval_seconds}s
                                            </p>
                                        </div>
                                        <div className="ml-auto flex items-center gap-2">
                                            <Button
                                                variant="outline"
                                                size="sm"
                                                render={<Link href={`/monitors/${monitor.id}/edit`} />}
                                            >
                                                Edit
                                            </Button>
                                            <Form
                                                action={`/monitors/${monitor.id}/pause`}
                                                method={monitor.is_paused ? 'delete' : 'post'}
                                            >
                                                {({ processing }) => (
                                                    <Button
                                                        type="submit"
                                                        variant="outline"
                                                        size="sm"
                                                        disabled={processing}
                                                    >
                                                        {monitor.is_paused ? 'Resume' : 'Pause'}
                                                    </Button>
                                                )}
                                            </Form>
                                            <AlertDialog>
                                                <AlertDialogTrigger
                                                    render={
                                                        <Button variant="outline" size="sm">
                                                            Delete
                                                        </Button>
                                                    }
                                                />
                                                <AlertDialogContent>
                                                    <AlertDialogHeader>
                                                        <AlertDialogTitle>Delete this monitor?</AlertDialogTitle>
                                                        <AlertDialogDescription>
                                                            {monitor.name} will be permanently deleted. This action
                                                            cannot be undone.
                                                        </AlertDialogDescription>
                                                    </AlertDialogHeader>
                                                    <AlertDialogFooter>
                                                        <AlertDialogCancel>Cancel</AlertDialogCancel>
                                                        <AlertDialogCancel
                                                            variant="destructive"
                                                            value="confirm"
                                                            action={() => router.delete(`/monitors/${monitor.id}`)}
                                                            data-agent-confirm={`Deletes the monitor ${monitor.name}`}
                                                        >
                                                            Delete forever
                                                        </AlertDialogCancel>
                                                    </AlertDialogFooter>
                                                </AlertDialogContent>
                                            </AlertDialog>
                                        </div>
                                    </CardContent>
                                </Card>
                            </li>
                        ))}
                    </ul>
                )}

                <Button variant="link" render={<Link href="/dashboard" />} className="mt-6 px-0">
                    Back to dashboard
                </Button>
            </main>
        </div>
    );
}
