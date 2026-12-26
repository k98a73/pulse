import '../css/app.css';
import { socketId, createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho, echo as laravelEcho } from '@laravel/echo-react';

// Without a Reverb app key, Echo can't connect. Pages must still load in that case.
const realtime = Boolean(import.meta.env.VITE_REVERB_APP_KEY);

if (realtime) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
    });

    socketId.resolveUsing(() => laravelEcho().socketId());
}

void createInertiaApp({
    serverHead: true,
    ...(realtime ? { live: echo() } : {}),
    progress: {
        color: '#F53003',
    },
});
