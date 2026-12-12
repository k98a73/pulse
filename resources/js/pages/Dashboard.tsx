import { Form, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface Props {
    team: {
        id: number;
        name: string;
        slug: string;
    };
}

export default function Dashboard({ team }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <Form action="/logout" method="post" className="absolute top-6 right-6">
                {({ processing }) => (
                    <Button type="submit" variant="outline" disabled={processing}>
                        Log out
                    </Button>
                )}
            </Form>
            <Card className="w-full max-w-sm">
                <CardHeader>
                    <CardTitle>Dashboard</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-2 text-sm text-muted-foreground">
                    <p>Team: {team.name}</p>
                    <Button variant="link" render={<Link href="/monitors" />} className="self-start px-0">
                        Monitors
                    </Button>
                </CardContent>
            </Card>
        </div>
    );
}
