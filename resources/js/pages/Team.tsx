import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface Props {
    team: {
        id: number;
        name: string;
        slug: string;
    };
}

export default function Team({ team }: Props) {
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
                    <CardTitle>{team.name}</CardTitle>
                </CardHeader>
                <CardContent className="text-sm text-muted-foreground">Slug: {team.slug}</CardContent>
            </Card>
        </div>
    );
}
