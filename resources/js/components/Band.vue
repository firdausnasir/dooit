<script setup lang="ts">
// The small stage: one bill, one pool, or the cycle. A small line, one large thing, a line
// under it, and the buttons at the bottom. With buttons it has one height in every state,
// so none of them moves when the state changes.
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import type { Mood } from '@/types';

defineProps<{ top: string; mood?: Mood; line?: string; flag?: string; eyes?: boolean }>();
</script>

<template>
    <section class="stage flex flex-col rounded-[2rem] p-5" :class="$slots.foot ? 'min-h-78' : 'sm:p-8'" :data-mood="mood" :style="{ viewTransitionName: 'stage' }">
        <Aurora />
        <div class="flex min-h-5 items-center gap-2">
            <span v-if="flag" class="flag">{{ flag }}</span>
            <p class="eyebrow min-w-0 flex-1 text-ink-muted">{{ top }}</p>
            <Eyes v-if="eyes" class="shrink-0 text-[2rem]" />
        </div>
        <div class="leading-none font-bold" :class="eyes ? 'mt-9 text-[2rem] sm:text-[2.6rem]' : 'mt-4 text-[clamp(2.5rem,12.5vw,3.25rem)] lg:text-[3.25rem]'"><slot /></div>
        <p v-if="!eyes" class="mt-3.5 min-h-5 text-[15px] leading-snug font-medium text-ink-muted">{{ line }}</p>
        <div v-if="$slots.foot" class="mt-5 grid min-h-13 flex-1 grid-cols-2 content-end gap-3 [&>*:only-child]:col-span-2"><slot name="foot" /></div>
    </section>
</template>
