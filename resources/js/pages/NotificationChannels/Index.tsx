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
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

interface NotificationChannel {
    id: number;
    type: string;
}

interface Props {
    channels: NotificationChannel[];
}

export default function Index({ channels }: Props) {
    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <h1 className="mb-6 text-lg font-medium">Notifications</h1>

                <Form action="/notification-channels" method="post" resetOnSuccess={['target']}>
                    {({ errors, processing }) => (
                        <FieldGroup className="mb-8">
                            <Field data-invalid={!!errors.target || undefined}>
                                <FieldLabel htmlFor="target">Slack Incoming Webhook URL</FieldLabel>
                                <input type="hidden" name="type" value="slack" />
                                <div className="flex gap-2">
                                    <Input
                                        id="target"
                                        type="url"
                                        name="target"
                                        required
                                        placeholder="https://hooks.slack.com/services/..."
                                        aria-invalid={!!errors.target || undefined}
                                    />
                                    <Button type="submit" disabled={processing}>
                                        Add Slack
                                    </Button>
                                </div>
                                <FieldError>{errors.target}</FieldError>
                            </Field>
                        </FieldGroup>
                    )}
                </Form>

                {channels.length === 0 ? (
                    <Empty className="border">
                        <EmptyHeader>
                            <EmptyTitle>No notification channels</EmptyTitle>
                            <EmptyDescription>Add a Slack webhook to hear about incidents.</EmptyDescription>
                        </EmptyHeader>
                    </Empty>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {channels.map((channel) => (
                            <li key={channel.id}>
                                <Card>
                                    <CardContent className="flex items-center justify-between gap-3">
                                        <p className="text-sm">Slack webhook #{channel.id}</p>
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
                                                    <AlertDialogTitle>Delete this channel?</AlertDialogTitle>
                                                    <AlertDialogDescription>
                                                        Incident notifications will stop going to this Slack channel.
                                                    </AlertDialogDescription>
                                                </AlertDialogHeader>
                                                <AlertDialogFooter>
                                                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                                                    <AlertDialogCancel
                                                        variant="destructive"
                                                        value="confirm"
                                                        action={() =>
                                                            router.delete(`/notification-channels/${channel.id}`)
                                                        }
                                                        data-agent-confirm={`Deletes the Slack channel #${channel.id}`}
                                                    >
                                                        Delete
                                                    </AlertDialogCancel>
                                                </AlertDialogFooter>
                                            </AlertDialogContent>
                                        </AlertDialog>
                                    </CardContent>
                                </Card>
                            </li>
                        ))}
                    </ul>
                )}

                <Button variant="link" render={<Link href="/monitors" />} className="mt-6 px-0">
                    Back to monitors
                </Button>
            </main>
        </div>
    );
}
