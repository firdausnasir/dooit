<script setup lang="ts">
// The parts that never move. Phone: a tab bar with Add in it. Desktop: the menu on the left.
import { Link, router, usePage } from '@inertiajs/vue3';
import { CreditCard, House, LogOut, Plus, Settings } from '@lucide/vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import Dialogs from '@/components/Dialogs.vue';
import Logo from '@/components/Logo.vue';
import { Button } from '@/components/ui/button';
import { Toaster } from '@/components/ui/sonner';
import { AWAY, isAway, say } from '@/lib/act';
import { close } from '@/lib/dialogs';
import { addFiles, setChooser } from '@/lib/files';
import { notice, start } from '@/lib/fresh';
import { takeShared } from '@/lib/offline';
import { logout } from '@/lib/session';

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
const user = computed(() => page.props.auth?.user);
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
    setChooser(() => take());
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
    <div class="min-h-dvh lg:grid lg:grid-cols-[16rem_1fr]">
        <aside class="dark dark-menu sticky top-0 hidden h-dvh flex-col gap-7 bg-menu px-4 py-6 text-foreground lg:flex">
            <Logo class="px-2" />
            <Button variant="neon" size="lg" class="press justify-start" @click="take()"><Plus aria-hidden="true" />Add statements</Button>
            <nav aria-label="Dooit" class="flex-1">
                <ul class="space-y-1">
                    <li v-for="p in PLACES" :key="p.to">
                        <Link
                            :href="p.to"
                            prefetch
                            :aria-current="here === p.to ? 'page' : undefined"
                            class="group flex h-11 items-center gap-3 rounded-xl px-3 font-medium text-muted-foreground outline-none hover:bg-secondary/60 hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 aria-[current]:bg-secondary aria-[current]:text-foreground"
                        >
                            <component :is="p.icon" class="size-5" aria-hidden="true" />{{ p.name }}
                            <span class="ml-auto hidden size-2 rounded-full bg-neon group-aria-[current]:block" aria-hidden="true" />
                        </Link>
                    </li>
                </ul>
            </nav>
            <div v-if="user" class="flex items-center gap-3 rounded-2xl bg-secondary/60 p-2 pl-3">
                <span class="grid size-9 shrink-0 place-items-center rounded-full bg-neon font-display text-base font-extrabold text-neon-foreground" aria-hidden="true">{{
                    user.name.slice(0, 1).toUpperCase()
                }}</span>
                <span class="min-w-0 flex-1 truncate font-medium">{{ user.name }}</span>
                <Button variant="ghost" size="icon-lg" class="rounded-full text-muted-foreground" aria-label="Log out" title="Log out" @click="logout()"
                    ><LogOut aria-hidden="true"
                /></Button>
            </div>
        </aside>

        <main class="mx-auto w-full max-w-7xl px-4 pb-[calc(7.5rem+env(safe-area-inset-bottom))] sm:px-6 lg:px-8 lg:pb-12">
            <slot />
        </main>

        <!-- A pill that floats over the page, with Add as the one bright thing in it. -->
        <nav aria-label="Dooit" class="pointer-events-none fixed inset-x-0 bottom-0 z-30 px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:hidden">
            <ul
                class="pointer-events-auto mx-auto flex h-16 max-w-sm items-center gap-1 rounded-full bg-ink/92 p-1.5 text-ink-foreground shadow-xl shadow-ink/25 ring-1 ring-white/10 backdrop-blur-xl backdrop-saturate-150"
            >
                <li v-for="p in PLACES" :key="p.to" class="flex-1">
                    <Link
                        :href="p.to"
                        :aria-current="here === p.to ? 'page' : undefined"
                        class="press flex h-13 flex-col items-center justify-center gap-0.5 rounded-full text-[11px] font-semibold text-ink-muted outline-none focus-visible:ring-3 focus-visible:ring-neon/60 aria-[current]:bg-ink-raised aria-[current]:text-ink-foreground"
                    >
                        <component :is="p.icon" class="size-5" aria-hidden="true" />
                        {{ p.name }}
                    </Link>
                </li>
                <li>
                    <button
                        type="button"
                        aria-label="Add statements"
                        class="press grid size-13 place-items-center rounded-full bg-neon text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                        @click="take()"
                    >
                        <Plus class="size-6" stroke-width="2.5" aria-hidden="true" />
                    </button>
                </li>
            </ul>
        </nav>

        <input ref="input" type="file" accept="application/pdf,.pdf" multiple hidden @change="choose" />
        <div
            v-if="dropping"
            class="pointer-events-none fixed inset-3 z-50 grid place-items-center rounded-[2rem] border-4 border-dashed border-neon bg-ink/92 font-display text-3xl font-extrabold tracking-tight text-ink-foreground"
        >
            <span>Drop them. Dooit will <span class="highlight">do it</span>.</span>
        </div>
        <Dialogs />
        <Toaster
            position="bottom-center"
            :mobile-offset="{ bottom: '104px' }"
            :toast-options="{
                classes: { toast: 'font-sans! text-base! rounded-2xl!', actionButton: 'h-9! rounded-full! bg-primary! px-4! text-sm! font-semibold! text-primary-foreground!' },
            }"
        />
    </div>
</template>
