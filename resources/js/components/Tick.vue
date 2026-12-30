<script setup lang="ts">
// The ring at the right end of every bill he pays himself. 48 px to press, 36 px to see,
// in one place on every row. It has three looks: open, off (dashed) and just ticked
// (lime). quiet is a grey ring, for a bill that is not due for a while. The row says when a press will ask for something first, and so does its name.
import { Check } from '@lucide/vue';
import { computed } from 'vue';
import type { Tick } from '@/types';

const props = defineProps<{ tick: Tick; name: string; off?: boolean; done?: boolean; quiet?: boolean }>();
defineEmits<{ press: [] }>();

const label = computed(() => {
    const { kind, early, dates } = props.tick;
    if (props.done) return `${props.name} is paid`;
    if (kind === 'many') return `Mark ${dates.length} payments of ${props.name} paid. Opens the list`;
    return `Mark ${props.name} paid${early ? ' early' : ''}${kind === 'ask' ? '. Asks the amount' : ''}`;
});
const look = computed(() => {
    if (props.done) return 'bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset';
    if (props.off) return 'border-2 border-dashed border-quiet';
    return `border-2 bg-card group-hover:bg-accent ${props.quiet ? 'border-quiet group-hover:border-foreground' : 'border-foreground'}`;
});
</script>

<template>
    <button
        type="button"
        class="group grid size-12 shrink-0 place-items-center rounded-full outline-none"
        :disabled="off"
        :aria-disabled="done || undefined"
        :aria-label="label"
        @click="$emit('press')"
    >
        <span class="press grid size-9 place-items-center rounded-full group-focus-visible:ring-3 group-focus-visible:ring-ring/50" :class="look">
            <Check v-if="done" class="size-5 animate-pop" stroke-width="3" aria-hidden="true" />
        </span>
    </button>
</template>
