<script setup lang="ts">
// Something to finish or to choose: a drawer on a phone, a window on a desktop.
import { X } from '@lucide/vue';
import { useMediaQuery } from '@vueuse/core';
import { onUnmounted, watch } from 'vue';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogDescription, DialogTitle } from '@/components/ui/dialog';
import { Drawer, DrawerContent, DrawerDescription, DrawerTitle } from '@/components/ui/drawer';

const open = defineModel<boolean>('open', { required: true });
defineProps<{ title: string; text?: string }>();
const wide = useMediaQuery('(min-width: 640px)');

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
                    : 'max-h-[88dvh]! rounded-t-[2rem]! bg-card outline-none'
            "
            @open-auto-focus.prevent="(e: Event) => (e.currentTarget as HTMLElement | null)?.focus()"
        >
            <header class="flex items-center justify-between gap-3 px-5 pt-5 pb-3">
                <component :is="wide ? DialogTitle : DrawerTitle" class="font-display text-2xl leading-tight font-extrabold tracking-tight">{{ title }}</component>
                <Button variant="secondary" size="icon-lg" class="shrink-0 rounded-full" aria-label="Close" @click="open = false"><X class="size-5" aria-hidden="true" /></Button>
            </header>
            <div class="min-h-0 flex-1 space-y-4 overflow-y-auto overscroll-contain px-4 pb-4">
                <component :is="wide ? DialogDescription : DrawerDescription" :class="text ? 'px-1 text-sm' : 'sr-only'">{{ text ?? title }}</component>
                <slot />
            </div>
            <footer v-if="$slots.footer" class="flex gap-3 border-t px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))] *:flex-1"><slot name="footer" /></footer>
            <div v-else class="pb-[env(safe-area-inset-bottom)]" />
        </component>
    </component>
</template>
