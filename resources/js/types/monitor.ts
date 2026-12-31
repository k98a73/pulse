import type { Check } from '@/types/check';
import type { Incident } from '@/types/incident';

export interface Monitor {
    id: number;
    team_id: number;
    name: string;
    type: string;
    target: string;
    interval_seconds: number;
    timeout_seconds: number;
    expected_status: number;
    keyword: string | null;
    is_paused: boolean;
    next_check_at: string | null;
    ssl_expires_at: string | null;
    created_at: string;
    updated_at: string;
    open_incident?: Incident | null;
    latest_check?: Check;
}
