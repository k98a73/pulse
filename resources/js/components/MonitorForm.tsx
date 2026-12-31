import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import type { Monitor } from '@/types/monitor';

interface Props {
    action: string;
    method: 'post' | 'put';
    monitor?: Monitor;
    submitLabel: string;
}

export default function MonitorForm({ action, method, monitor, submitLabel }: Props) {
    const [type, setType] = useState(monitor?.type ?? 'http');
    const isHTTP = type === 'http';
    // TCP rows store expected_status as 0, which the HTTP field must not pre-fill.
    const expectedStatus = monitor && monitor.expected_status >= 100 ? monitor.expected_status : 200;

    return (
        <Form action={action} method={method}>
            {({ errors, processing }) => (
                <FieldGroup>
                    <Field data-invalid={!!errors.type || undefined}>
                        <FieldLabel>Type</FieldLabel>
                        <Select name="type" value={type} onValueChange={(value) => setType(value ?? 'http')}>
                            <SelectTrigger aria-invalid={!!errors.type || undefined}>
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="http">HTTP(S)</SelectItem>
                                <SelectItem value="tcp">TCP port</SelectItem>
                                <SelectItem value="ssl">SSL certificate</SelectItem>
                            </SelectContent>
                        </Select>
                        <FieldError>{errors.type}</FieldError>
                    </Field>

                    <Field data-invalid={!!errors.name || undefined}>
                        <FieldLabel htmlFor="name">Name</FieldLabel>
                        <Input
                            id="name"
                            type="text"
                            name="name"
                            required
                            autoFocus
                            defaultValue={monitor?.name}
                            aria-invalid={!!errors.name || undefined}
                        />
                        <FieldError>{errors.name}</FieldError>
                    </Field>

                    <Field data-invalid={!!errors.target || undefined}>
                        <FieldLabel htmlFor="target">{isHTTP ? 'Target URL' : 'Host and port'}</FieldLabel>
                        <Input
                            id="target"
                            type={isHTTP ? 'url' : 'text'}
                            name="target"
                            required
                            placeholder={isHTTP ? 'https://example.com' : 'example.com:443'}
                            defaultValue={monitor?.target}
                            aria-invalid={!!errors.target || undefined}
                        />
                        <FieldError>{errors.target}</FieldError>
                    </Field>

                    <div className={isHTTP ? 'grid grid-cols-3 gap-4' : 'grid grid-cols-2 gap-4'}>
                        <Field data-invalid={!!errors.interval_seconds || undefined}>
                            <FieldLabel htmlFor="interval_seconds">Interval (s)</FieldLabel>
                            <Input
                                id="interval_seconds"
                                type="number"
                                name="interval_seconds"
                                required
                                min={30}
                                defaultValue={String(monitor?.interval_seconds ?? 60)}
                                aria-invalid={!!errors.interval_seconds || undefined}
                            />
                            <FieldError>{errors.interval_seconds}</FieldError>
                        </Field>

                        <Field data-invalid={!!errors.timeout_seconds || undefined}>
                            <FieldLabel htmlFor="timeout_seconds">Timeout (s)</FieldLabel>
                            <Input
                                id="timeout_seconds"
                                type="number"
                                name="timeout_seconds"
                                required
                                min={1}
                                defaultValue={String(monitor?.timeout_seconds ?? 10)}
                                aria-invalid={!!errors.timeout_seconds || undefined}
                            />
                            <FieldError>{errors.timeout_seconds}</FieldError>
                        </Field>

                        {isHTTP && (
                            <Field data-invalid={!!errors.expected_status || undefined}>
                                <FieldLabel htmlFor="expected_status">Expected status</FieldLabel>
                                <Input
                                    id="expected_status"
                                    type="number"
                                    name="expected_status"
                                    required
                                    min={100}
                                    max={599}
                                    defaultValue={String(expectedStatus)}
                                    aria-invalid={!!errors.expected_status || undefined}
                                />
                                <FieldError>{errors.expected_status}</FieldError>
                            </Field>
                        )}
                    </div>

                    {isHTTP && (
                        <Field data-invalid={!!errors.keyword || undefined}>
                            <FieldLabel htmlFor="keyword">Keyword (optional)</FieldLabel>
                            <Input
                                id="keyword"
                                type="text"
                                name="keyword"
                                defaultValue={monitor?.keyword ?? ''}
                                aria-invalid={!!errors.keyword || undefined}
                            />
                            <FieldError>{errors.keyword}</FieldError>
                        </Field>
                    )}

                    <FieldError>{errors.monitors}</FieldError>

                    <div className="flex items-center gap-3">
                        <Button type="submit" disabled={processing}>
                            {submitLabel}
                        </Button>
                        <Button variant="ghost" render={<Link href="/monitors" />}>
                            Cancel
                        </Button>
                    </div>
                </FieldGroup>
            )}
        </Form>
    );
}
