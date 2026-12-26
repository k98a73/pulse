export interface Check {
    id: number;
    monitor_id: number;
    checked_at: string;
    ok: boolean;
    status_code: number | null;
    latency_ms: number;
    error: string | null;
    target: string | null;
    created_at: string;
    updated_at: string;
}
