<script setup lang="ts">
// Something to finish or to choose: a drawer on a phone, a window on a desktop. It is
// never taller than the screen: its title and its buttons stay, and what is between them
// scrolls. small names the action when the title is what it is about, and stack puts the
// buttons under each other. The focus starts at the field with data-first, except where
// that would open the keyboard of a phone.
import { X } from '@lucide/vue';
import { useMediaQuery } from '@vueuse/core';
import { computed, onUnmounted, watch } from 'vue';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Drawer, DrawerContent, DrawerDescription, DrawerTitle } from '@/components/ui/drawer';
import { useKeyboard } from '@/lib/keyboard';

const open = defineModel<boolean>('open', { required: true });
defineProps<{ title: string; small?: string; text?: string; stack?: boolean }>();
const wide = useMediaQuery('(min-width: 640px)');
const { typing, top, covered, onFocus } = useKeyboard();
const up = computed(() => typing.value && !wide.value);

// The Back of an Android phone closes this, and nothing else.
let watcher: { destroy(): void } | null = null;
function guard(on: boolean) {
    watcher?.destroy();
    watcher = null;
    const Watcher = (window as unknown as { CloseWatcher?: new () => { onclose: () => void; destroy(): void } }).CloseWatcher;
    if (!on || !Watcher) return;
    const made = new Watcher();
    made.onclose = () => (open.value = false);
    watcher = made;
}
function focus(e: Event) {
    const box = e.currentTarget as HTMLElement | null;
    const first = box?.querySelector<HTMLElement>('[data-first]');
    if (!(first instanceof HTMLInputElement)) return (first ?? box)?.focus();
    // An amount that is filled in already is replaced by what he types.
    if (wide.value) {
        first.focus();
        return first.select();
    }
    // On a phone the keyboard waits until he taps the field, so that he sees the whole
    // drawer first.
    // The drawer moves under his finger, so no click follows. The browser puts its cursor
    // in the field first.
    first.addEventListener('focus', () => setTimeout(() => first.select(), 50), { once: true });
    box?.focus();
}
// What he pressed to open this gets the focus back. Its row can be gone by then.
const from = document.activeElement as HTMLElement | null;
function back() {
    const target = from?.isConnected ? from : document.querySelector<HTMLElement>('h1');
    target?.focus({ preventScroll: true });
}
watch(open, guard, { immediate: true });
onUnmounted(() => guard(false));
</script>

<template>
    <component :is="wide ? Dialog : Drawer" v-model:open="open">
        <component
            :is="wide ? DialogContent : DrawerContent"
            :show-close-button="wide ? false : undefined"
            :class="
                wide
                    ? 'flex max-h-[85dvh] flex-col outline-none gap-0 rounded-[2rem] border-0 bg-card p-0 ring-1 ring-border/70 sm:max-w-md'
                    : ['rounded-t-[2rem]! bg-card outline-none', up ? 'mt-0! max-h-none!' : 'max-h-[94dvh]!']
            "
            :style="up ? { top: `calc(${top}px + env(safe-area-inset-top) + 0.5rem)`, paddingBottom: `${covered}px` } : undefined"
            @focusin="onFocus"
            @open-auto-focus.prevent="focus"
            @close-auto-focus.prevent="back"
        >
            <header class="flex items-center justify-between gap-3 px-5 pt-5 pb-3">
                <component :is="wide ? DialogTitle : DrawerTitle" class="min-w-0 text-2xl leading-tight font-extrabold wrap-anywhere">
                    <span v-if="small" class="mb-0.5 block text-[13px] leading-snug font-medium text-muted-foreground">{{ small }}</span>
                    {{ title }}
                </component>
                <Button variant="secondary" size="icon-lg" class="shrink-0 rounded-full" aria-label="Close" @click="open = false"><X class="size-5" aria-hidden="true" /></Button>
            </header>
            <div class="min-h-0 space-y-5 overflow-y-auto overscroll-contain px-5 pt-1 pb-5" :class="up ? 'shrink' : 'flex-1'">
                <component :is="wide ? DialogDescription : DrawerDescription" :class="text ? 'text-[15px] text-foreground' : 'sr-only'">{{ text ?? title }}</component>
                <slot />
            </div>
            <footer v-if="$slots.footer" class="border-t px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))]" :class="stack ? 'grid gap-2.5' : 'flex gap-3 *:flex-1'">
                <slot name="footer" />
            </footer>
            <div v-else class="pb-[env(safe-area-inset-bottom)]" />
        </component>
    </component>
</template>
