import { Form, Link } from '@inertiajs/react';

interface Props {
    team: {
        id: number;
        name: string;
        slug: string;
    };
}

export default function Dashboard({ team }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <Form action="/logout" method="post" className="absolute top-6 right-6">
                {({ processing }) => (
                    <button
                        type="submit"
                        disabled={processing}
                        className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm text-[#1b1b18] disabled:opacity-50"
                    >
                        Log out
                    </button>
                )}
            </Form>
            <main className="text-[#706f6c]">
                <h1 className="text-lg font-medium text-[#1b1b18]">Dashboard</h1>
                <p className="mt-1 text-sm">Team: {team.name}</p>
                <Link href="/monitors" className="mt-3 inline-block text-sm underline">
                    Monitors
                </Link>
            </main>
        </div>
    );
}
