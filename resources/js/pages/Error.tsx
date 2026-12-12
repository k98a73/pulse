import { Separator } from '@/components/ui/separator';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <main className="flex items-center gap-4 text-muted-foreground">
                <span className="text-lg font-medium text-foreground">{error.status}</span>
                <Separator orientation="vertical" className="h-6" />
                <p className="text-sm">{error.message}</p>
            </main>
        </div>
    );
}
