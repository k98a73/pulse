interface Props {
    team: {
        id: number;
        name: string;
        slug: string;
    };
}

export default function Team({ team }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
            <main className="text-[#706f6c]">
                <h1 className="text-lg font-medium text-[#1b1b18]">{team.name}</h1>
                <p className="mt-1 text-sm">Slug: {team.slug}</p>
            </main>
        </div>
    );
}
