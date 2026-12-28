<script setup lang="ts">
// The parts that never move. Phone: a tab bar with Add in it. Desktop: the menu on the left.
import { Link, router, usePage } from '@inertiajs/vue3';
import { CreditCard, House, Plus, Settings } from '@lucide/vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import Dialogs from '@/components/Dialogs.vue';
import Logo from '@/components/Logo.vue';
import { Button } from '@/components/ui/button';
import { Toaster } from '@/components/ui/sonner';
import { AWAY, isAway, say } from '@/lib/act';
import { close } from '@/lib/dialogs';
import { addFiles } from '@/lib/files';
import { notice, start } from '@/lib/fresh';
import { takeShared } from '@/lib/offline';

const PLACES = [
    { to: '/', name: 'Home', icon: House },
    { to: '/cards', name: 'Cards', icon: CreditCard },
    { to: '/settings', name: 'Settings', icon: Settings },
];

const page = usePage();
const here = computed(() => {
    const first = `/${page.url.split(/[/?]/)[1]}`;
    return first === '/cards' || first === '/settings' ? first : '/';
});

const input = ref<HTMLInputElement>();
const dropping = ref(false);

function take(files?: Iterable<File> | null) {
    if (page.props.offline) say('Offline. Try again when Dooit answers');
    else if (files) addFiles(files);
    else input.value?.click();
}

function choose(e: Event) {
    const box = e.target as HTMLInputElement;
    addFiles(box.files ?? []);
    box.value = '';
}

// PDFs can also be dropped anywhere on the window.
const hasFiles = (e: DragEvent) => e.dataTransfer?.types.includes('Files');
const over = (e: DragEvent) => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dropping.value = true;
};
const leave = (e: DragEvent) => {
    if (!e.relatedTarget) dropping.value = false;
};
const drop = (e: DragEvent) => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    dropping.value = false;
    take(e.dataTransfer?.files);
};

notice(page);
let path = location.pathname;
const stop = router.on('navigate', (event) => {
    notice(event.detail.page);
    if (path !== location.pathname) close();
    path = location.pathname;
});

// With the service worker there is always a page to show. Over plain http there is none.
const stopNetwork = router.on('networkError', () => say(AWAY));
const stopHttp = router.on('httpException', (event) => {
    if (!isAway(event.detail.response.status)) return;
    say(AWAY);
    return false;
});

onMounted(async () => {
    addEventListener('dragover', over);
    addEventListener('dragleave', leave);
    addEventListener('drop', drop);
    void start();
    if (location.search !== '?shared') return;
    router.replace({ url: location.pathname, preserveState: true, preserveScroll: true });
    const shared = await takeShared().catch(() => []);
    if (shared.length) take(shared);
});
onUnmounted(() => {
    stop();
    stopNetwork();
    stopHttp();
    removeEventListener('dragover', over);
    removeEventListener('dragleave', leave);
    removeEventListener('drop', drop);
});
</script>

<template>
    <div class="min-h-dvh lg:grid lg:grid-cols-[15rem_1fr]">
        <aside class="dark dark-menu sticky top-0 hidden h-dvh flex-col gap-6 bg-menu px-4 py-6 text-foreground lg:flex">
            <Logo class="px-2" />
            <Button variant="neon" size="lg" class="justify-start" @click="take()"><Plus aria-hidden="true" />Add statements</Button>
            <nav aria-label="Dooit">
                <ul class="space-y-1">
                    <li v-for="p in PLACES" :key="p.to">
                        <Link
                            :href="p.to"
                            prefetch
                            :aria-current="here === p.to ? 'page' : undefined"
                            class="flex h-11 items-center gap-3 rounded-xl px-3 font-medium text-muted-foreground outline-none hover:bg-secondary/60 hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 aria-[current]:bg-secondary aria-[current]:text-foreground"
                        >
                            <component :is="p.icon" class="size-5" aria-hidden="true" />{{ p.name }}
                        </Link>
                    </li>
                </ul>
            </nav>
        </aside>

        <main class="mx-auto w-full max-w-5xl px-4 pb-[calc(6.5rem+env(safe-area-inset-bottom))] sm:px-6 lg:pb-12">
            <slot />
        </main>

        <nav aria-label="Dooit" class="fixed inset-x-0 bottom-0 z-30 border-t bg-card pb-[env(safe-area-inset-bottom)] lg:hidden">
            <ul class="mx-auto flex h-17 max-w-lg items-center px-2 *:flex-1">
                <li v-for="p in PLACES" :key="p.to">
                    <Link
                        :href="p.to"
                        :aria-current="here === p.to ? 'page' : undefined"
                        class="group flex flex-col items-center gap-0.5 rounded-xl py-1 text-xs font-semibold text-muted-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring/50 aria-[current]:text-foreground"
                    >
                        <span class="grid h-8 w-14 place-items-center rounded-full group-aria-[current]:bg-primary group-aria-[current]:text-primary-foreground">
                            <component :is="p.icon" class="size-5" aria-hidden="true" />
                        </span>
                        {{ p.name }}
                    </Link>
                </li>
                <li>
                    <button
                        type="button"
                        aria-label="Add statements"
                        class="flex w-full flex-col items-center gap-0.5 rounded-xl py-1 text-xs font-semibold outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                        @click="take()"
                    >
                        <span class="grid h-8 w-14 place-items-center rounded-full bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset"
                            ><Plus class="size-5" aria-hidden="true"
                        /></span>
                        Add
                    </button>
                </li>
            </ul>
        </nav>

        <input ref="input" type="file" accept="application/pdf,.pdf" multiple hidden @change="choose" />
        <div
            v-if="dropping"
            class="pointer-events-none fixed inset-3 z-50 grid place-items-center rounded-3xl border-4 border-dashed border-primary bg-background/90 text-2xl font-bold"
        >
            Drop the PDFs to add them
        </div>
        <Dialogs />
        <Toaster
            position="bottom-center"
            :mobile-offset="{ bottom: '96px' }"
            :toast-options="{
                classes: { toast: 'font-sans! text-base! rounded-2xl!', actionButton: 'h-9! rounded-full! bg-primary! px-4! text-sm! font-semibold! text-primary-foreground!' },
            }"
        />
    </div>
</template>
