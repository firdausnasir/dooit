// Which page was on the screen before this one.
import { router } from '@inertiajs/vue3';

let before = '';
let now = location.pathname;

router.on('navigate', (event) => {
    const path = new URL(event.detail.page.url, location.origin).pathname;
    if (path === now) return;
    before = now;
    now = path;
});

export const cameFrom = (path: string) => before === path;
