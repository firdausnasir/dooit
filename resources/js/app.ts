import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/vue3';
import AppLayout from '@/layouts/AppLayout.vue';

void createInertiaApp({
    title: (title) => (title ? `${title} · Dooit` : 'Dooit'),
    layout: () => AppLayout,
    serverHead: true,
    progress: { includeCSS: false }, // see app.css
});

// A new page starts at its title, also for a keyboard or a screen reader.
let path = location.pathname;
router.on('navigate', () => {
    if (path === location.pathname) return;
    path = location.pathname;
    setTimeout(() => document.querySelector<HTMLElement>('h1')?.focus({ preventScroll: true }));
});
