<script setup lang="ts">
// The parts that never move. Phone: a pill of glass at the bottom, with Add next to it.
// Desktop: a bar of glass at the top.
import { Link, router, usePage } from '@inertiajs/vue3';
import { CreditCard, House, LogOut, Plus, Settings } from '@lucide/vue';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import Dialogs from '@/components/Dialogs.vue';
import Eyes from '@/components/Eyes.vue';
import Logo from '@/components/Logo.vue';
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
    <div class="min-h-dvh">
        <!-- Desktop: a bar of glass that floats over the page. -->
        <!-- Its two ends stand over the two edges of the page under it. -->
        <header class="pointer-events-none fixed inset-x-0 top-4 z-30 mx-auto hidden w-full max-w-7xl px-8 lg:block" :style="{ viewTransitionName: 'menu' }">
            <div class="glass pointer-events-auto flex h-16 items-center gap-2 rounded-full pr-2 pl-6">
                <Logo />
                <nav aria-label="Dooit" class="ml-6 flex-1">
                    <ul class="flex gap-1">
                        <li v-for="p in PLACES" :key="p.to">
                            <Link
                                :href="p.to"
                                prefetch
                                view-transition
                                :aria-current="here === p.to ? 'page' : undefined"
                                class="flex h-10 items-center gap-2 rounded-full px-4 text-[15px] font-medium text-ink-muted outline-none hover:text-ink-foreground focus-visible:ring-3 focus-visible:ring-neon/60 aria-[current]:bg-white/10 aria-[current]:text-ink-foreground"
                            >
                                <component :is="p.icon" class="size-4.5" aria-hidden="true" />{{ p.name }}
                            </Link>
                        </li>
                    </ul>
                </nav>
                <template v-if="user">
                    <span class="max-w-40 truncate text-sm text-ink-muted">{{ user.name }}</span>
                    <button
                        type="button"
                        class="press grid size-10 place-items-center rounded-full text-ink-muted outline-none hover:bg-white/10 hover:text-ink-foreground focus-visible:ring-3 focus-visible:ring-neon/60"
                        aria-label="Log out"
                        title="Log out"
                        @click="logout()"
                    >
                        <LogOut class="size-4.5" aria-hidden="true" />
                    </button>
                </template>
                <button
                    type="button"
                    class="press inline-flex h-12 items-center gap-2 rounded-full bg-neon pr-6 pl-5 text-[15px] font-semibold text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                    @click="take()"
                >
                    <Plus class="size-5" stroke-width="2.5" aria-hidden="true" />Add statements
                </button>
            </div>
        </header>

        <main class="mx-auto w-full max-w-7xl px-4 pb-[calc(7.5rem+env(safe-area-inset-bottom))] sm:px-6 lg:px-8 lg:pt-28 lg:pb-16">
            <slot />
        </main>

        <!-- Phone: the places as a pill of glass, and Add as the one bright thing next to it. -->
        <nav
            aria-label="Dooit"
            class="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center gap-2.5 px-4 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:hidden"
            :style="{ viewTransitionName: 'dock' }"
        >
            <ul class="glass pointer-events-auto flex h-16 w-full max-w-72 items-center gap-1 rounded-full p-1.5">
                <li v-for="p in PLACES" :key="p.to" class="flex-1">
                    <Link
                        :href="p.to"
                        view-transition
                        :aria-current="here === p.to ? 'page' : undefined"
                        class="press flex h-13 flex-col items-center justify-center gap-0.5 rounded-full text-[11px] font-semibold text-ink-muted outline-none focus-visible:ring-3 focus-visible:ring-neon/60 aria-[current]:bg-white/12 aria-[current]:text-ink-foreground"
                    >
                        <component :is="p.icon" class="size-5" aria-hidden="true" />
                        {{ p.name }}
                    </Link>
                </li>
            </ul>
            <button
                type="button"
                aria-label="Add statements"
                class="press pointer-events-auto grid size-16 shrink-0 place-items-center rounded-full bg-neon text-neon-foreground shadow-[0_14px_30px_-12px_rgb(3_4_12/0.6)] ring-1 ring-neon-edge outline-none ring-inset focus-visible:ring-3 focus-visible:ring-ring/60"
                @click="take()"
            >
                <Plus class="size-7" stroke-width="2.5" aria-hidden="true" />
            </button>
        </nav>

        <input ref="input" type="file" accept="application/pdf,.pdf" multiple hidden @change="choose" />
        <!-- PDFs over the window: the eyes have seen them. -->
        <div
            v-if="dropping"
            class="stage pointer-events-none fixed inset-3 z-50 grid place-items-center rounded-[2.25rem] border-2 border-dashed border-neon/70 p-6 text-center"
            data-mood="less"
        >
            <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
            <div>
                <Eyes class="text-[5.5rem]" />
                <p class="mt-6 text-4xl font-extrabold sm:text-5xl">Drop them. <span class="text-neon">Dooit will do it.</span></p>
            </div>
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
