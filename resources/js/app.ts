import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/vue3';
import AppLayout from '@/layouts/AppLayout.vue';
import AuthLayout from '@/layouts/AuthLayout.vue';

void createInertiaApp({
    title: (title) => (title ? `${title} · Dooit` : 'Dooit'),
    // The login and the first setup have no menu: there is nothing to go to yet.
    layout: (name: string) => (name.startsWith('Auth/') ? AuthLayout : AppLayout),
    serverHead: true,
    progress: { includeCSS: false }, // see app.css
});

// A new page starts at its title, also for a keyboard or a screen reader. Another month
// is the same page with other numbers, and the focus stays on what was pressed.
const MONTH = 'Months/Show';
let path = location.pathname;
let shown = '';
router.on('navigate', (event) => {
    const before = shown;
    shown = event.detail.page.component;
    if (path === location.pathname) return;
    path = location.pathname;
    if (before === MONTH && shown === MONTH) return;
    setTimeout(() => document.querySelector<HTMLElement>('h1')?.focus({ preventScroll: true }));
});
