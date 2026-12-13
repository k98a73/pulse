import MonitorForm from '@/components/MonitorForm';
import type { Monitor } from '@/types/monitor';

interface Props {
    monitor: Monitor;
}

export default function Edit({ monitor }: Props) {
    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <h1 className="mb-6 text-lg font-medium">Edit {monitor.name}</h1>
                <MonitorForm
                    action={`/monitors/${monitor.id}`}
                    method="put"
                    monitor={monitor}
                    submitLabel="Save changes"
                />
            </main>
        </div>
    );
}
