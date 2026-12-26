import type { Check } from '@/types/check';
import type { Monitor } from '@/types/monitor';

export type MonitorStatus = 'Paused' | 'Down' | 'Not checked yet' | 'Up' | 'Failing';

export function monitorStatus(monitor: Monitor, latestCheck: Check | undefined): MonitorStatus {
    if (monitor.is_paused) return 'Paused';
    if (monitor.open_incident) return 'Down';
    // A check of a previous target says nothing about the current one. Checks saved before targets were stored have none.
    if (!latestCheck || (latestCheck.target !== null && latestCheck.target !== monitor.target))
        return 'Not checked yet';
    return latestCheck.ok ? 'Up' : 'Failing';
}
