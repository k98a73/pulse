import '../css/app.css';
import { socketId, createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho, echo as laravelEcho } from '@laravel/echo-react';

// Without an app key, Echo can't connect. Pages must still load in that case.
// Production publishes through Pusher (its cluster hosts differ from Reverb's), local dev through Reverb.
const pusherKey = import.meta.env.VITE_PUSHER_APP_KEY;
const realtime = Boolean(pusherKey || import.meta.env.VITE_REVERB_APP_KEY);

if (realtime) {
    configureEcho(
        pusherKey ? { broadcaster: 'pusher', namespace: false } : { broadcaster: 'reverb', namespace: false },
    );

    socketId.resolveUsing(() => laravelEcho().socketId());
}

void createInertiaApp({
    serverHead: true,
    ...(realtime ? { live: echo() } : {}),
    progress: {
        color: '#F53003',
    },
});
