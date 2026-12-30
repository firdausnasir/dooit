<script setup lang="ts">
// The parts that never move: the menu, at the top of a desktop and in reach of the thumb
// on a phone. A form on a phone has its own buttons there instead.
import { Link, router, usePage } from '@inertiajs/vue3';
import { PiggyBank, ReceiptText, Settings } from '@lucide/vue';
import { computed, onMounted, onUnmounted } from 'vue';
import Dialogs from '@/components/Dialogs.vue';
import Logo from '@/components/Logo.vue';
import Messages from '@/components/Messages.vue';
import { isAway, sayAway } from '@/lib/act';
import { close } from '@/lib/dialogs';
import { notice, start } from '@/lib/fresh';
import { wide } from '@/lib/wide';

const PLACES = [
    { to: '/', name: 'Bills', icon: ReceiptText },
    { to: '/pools', name: 'Pools', icon: PiggyBank },
    { to: '/settings', name: 'Settings', icon: Settings },
];

const page = usePage();
// The bills are the first screen, and one bill is under /bills.
const here = computed(() => `/${page.url.split(/[/?#]/)[1] ?? ''}`.replace(/^\/bills$/, '/'));
const isForm = computed(() => page.component.endsWith('/Form'));

notice(page);
let path = location.pathname;
const stop = router.on('navigate', (event) => {
    notice(event.detail.page);
    if (path !== location.pathname) close();
    path = location.pathname;
});

// With the service worker there is always a page to show. Over plain http there is none.
const stopNetwork = router.on('networkError', () => sayAway());
const stopHttp = router.on('httpException', (event) => {
    if (!isAway(event.detail.response.status)) return;
    sayAway();
    return false;
});

onMounted(() => void start());
onUnmounted(() => {
    stop();
    stopNetwork();
    stopHttp();
});
</script>

<template>
    <div class="min-h-dvh">
        <!-- Its two ends stand over the two edges of the page under it. -->
        <header v-if="wide" class="pointer-events-none fixed inset-x-0 top-4 z-30 mx-auto w-full max-w-7xl px-8" :style="{ viewTransitionName: 'menu' }">
            <div class="glass pointer-events-auto flex h-16 items-center justify-between rounded-full pr-3 pl-6">
                <Logo />
                <nav aria-label="Dooit">
                    <ul class="flex gap-1">
                        <li v-for="p in PLACES" :key="p.to">
                            <Link
                                :href="p.to"
                                prefetch
                                view-transition
                                :aria-current="here === p.to ? 'page' : undefined"
                                class="flex h-11 items-center gap-2 rounded-full px-4 text-[15px] font-medium text-ink-muted outline-none hover:text-ink-foreground focus-visible:ring-3 focus-visible:ring-ring/60 aria-[current]:bg-white/10 aria-[current]:text-ink-foreground"
                            >
                                <component :is="p.icon" class="size-4.5" aria-hidden="true" />{{ p.name }}
                            </Link>
                        </li>
                    </ul>
                </nav>
            </div>
        </header>

        <main class="mx-auto w-full max-w-7xl px-4 pb-[calc(7.5rem+env(safe-area-inset-bottom))] sm:px-6 lg:px-8 lg:pt-28 lg:pb-16">
            <slot />
        </main>

        <nav
            v-if="!wide && !isForm"
            aria-label="Dooit"
            class="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
            :style="{ viewTransitionName: 'dock' }"
        >
            <ul class="glass pointer-events-auto flex h-16 w-full max-w-md items-center gap-1 rounded-full p-1.5">
                <li v-for="p in PLACES" :key="p.to" class="flex-1">
                    <Link
                        :href="p.to"
                        view-transition
                        :aria-current="here === p.to ? 'page' : undefined"
                        class="press flex h-13 flex-col items-center justify-center gap-0.5 rounded-full text-[11px] font-semibold text-ink-muted outline-none focus-visible:ring-3 focus-visible:ring-ring/60 aria-[current]:bg-white/12 aria-[current]:text-ink-foreground"
                    >
                        <component :is="p.icon" class="size-5" aria-hidden="true" />
                        {{ p.name }}
                    </Link>
                </li>
            </ul>
        </nav>

        <Dialogs />
        <Messages :low="wide ? 32 : 88" />
    </div>
</template>
