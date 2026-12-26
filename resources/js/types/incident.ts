export interface Incident {
    id: number;
    monitor_id: number;
    started_at: string;
    resolved_at: string | null;
    created_at: string;
    updated_at: string;
}
