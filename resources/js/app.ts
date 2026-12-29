import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/vue3';
import AppLayout from '@/layouts/AppLayout.vue';
import AuthLayout from '@/layouts/AuthLayout.vue';

// Two choices of an older version. The colours follow the device now, and what is kept for
// offline use is always kept.
try {
    localStorage.removeItem('theme');
    localStorage.removeItem('offline');
} catch {
    // The browser keeps nothing at all.
}

void createInertiaApp({
    title: (title) => (title ? `${title} · Dooit` : 'Dooit'),
    // The login and the first setup have no menu: there is nothing to go to yet.
    layout: (name: string) => (name.startsWith('Auth/') ? AuthLayout : AppLayout),
    serverHead: true,
    progress: { includeCSS: false }, // see app.css
});

// A new page starts at its title, also for a keyboard or a screen reader. On a desktop
// that is the title of what opened beside the list. A form can name a field instead.
let path = location.pathname;
router.on('navigate', () => {
    if (path === location.pathname) return;
    path = location.pathname;
    const find = (name: string) => document.querySelector<HTMLElement>(name);
    setTimeout(() => {
        const field = find('[data-start]');
        (field ?? find('[data-title]') ?? find('h1'))?.focus({ preventScroll: true });
        // A field can be far down, and on a phone the buttons stand over the end of the page.
        field?.scrollIntoView({ block: 'center' });
    });
});
