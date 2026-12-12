import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

export default function Login() {
    return (
        <div className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <Card className="w-full max-w-sm">
                <CardHeader>
                    <CardTitle>Log in</CardTitle>
                </CardHeader>
                <CardContent>
                    <Form action="/login" method="post">
                        {({ errors, processing }) => (
                            <FieldGroup>
                                <Field data-invalid={!!errors.email || undefined}>
                                    <FieldLabel htmlFor="email">Email</FieldLabel>
                                    <Input
                                        id="email"
                                        type="email"
                                        name="email"
                                        required
                                        autoFocus
                                        aria-invalid={!!errors.email || undefined}
                                    />
                                    <FieldError>{errors.email}</FieldError>
                                </Field>

                                <Field data-invalid={!!errors.password || undefined}>
                                    <FieldLabel htmlFor="password">Password</FieldLabel>
                                    <Input
                                        id="password"
                                        type="password"
                                        name="password"
                                        required
                                        aria-invalid={!!errors.password || undefined}
                                    />
                                    <FieldError>{errors.password}</FieldError>
                                </Field>

                                <Field orientation="horizontal">
                                    <Checkbox id="remember" name="remember" />
                                    <FieldLabel htmlFor="remember" className="font-normal">
                                        Remember me
                                    </FieldLabel>
                                </Field>

                                <Button type="submit" disabled={processing}>
                                    Log in
                                </Button>
                            </FieldGroup>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </div>
    );
}
