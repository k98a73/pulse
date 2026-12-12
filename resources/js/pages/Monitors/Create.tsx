import MonitorForm from '@/components/MonitorForm';

export default function Create() {
    return (
        <div className="min-h-screen bg-background px-6 py-10 text-foreground">
            <main className="mx-auto w-full max-w-3xl">
                <h1 className="mb-6 text-lg font-medium">New monitor</h1>
                <MonitorForm action="/monitors" method="post" submitLabel="Create monitor" />
            </main>
        </div>
    );
}
