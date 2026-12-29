<script setup lang="ts">
// The day of the month on which something starts: all 31 at once. One of them is in the
// tab order, and the arrow keys go to the others.
import { ref } from 'vue';

const props = defineProps<{ label: string; now: number }>();
const day = defineModel<number>({ required: true });
const box = ref<HTMLElement>();

function move(step: number) {
    const next = day.value + step;
    if (next < 1 || next > 31) return;
    day.value = next;
    box.value?.querySelectorAll<HTMLElement>('button')[next - 1]?.focus();
}
const look = (d: number) => {
    if (d === day.value) return 'bg-primary text-primary-foreground';
    return d === props.now ? 'border-2 border-foreground' : 'hover:bg-accent';
};
</script>

<template>
    <div
        ref="box"
        role="radiogroup"
        :aria-label="label"
        class="grid grid-cols-7 gap-1"
        @keydown.left.prevent="move(-1)"
        @keydown.right.prevent="move(1)"
        @keydown.up.prevent="move(-7)"
        @keydown.down.prevent="move(7)"
    >
        <button
            v-for="d in 31"
            :key="d"
            type="button"
            role="radio"
            :aria-checked="d === day"
            :aria-label="d === now ? `${d}, now` : String(d)"
            :tabindex="d === day ? 0 : -1"
            :data-first="d === day || undefined"
            class="press h-11 rounded-xl text-[15px] leading-none font-semibold tabular-nums outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            :class="look(d)"
            @click="day = d"
        >
            {{ d }}<span v-if="d === now" class="mt-0.5 block text-[11px] leading-none font-medium">now</span>
        </button>
    </div>
</template>
