<script setup lang="ts">
// A large number. Each digit stands in its own slot and rolls on to the next one when the
// number changes. The text is what the server sent: nothing here does arithmetic.
//   count: how many bills. No currency, and it rolls into place when it comes.
//   stage: money on the stage, as large as fits, with small cents.
//   page: money at the top of a list.
import { computed, onMounted, ref } from 'vue';

const props = withDefaults(defineProps<{ value: string; look?: 'count' | 'stage' | 'page' }>(), { look: 'page' });

const DIGITS = '0123456789';
const cut = computed(() => (props.look === 'stage' ? props.value.lastIndexOf('.') : props.value.length));
// A place is counted from the right, so 1,000.00 and 900.00 have their cents in one slot.
const chars = computed(() => [...props.value].map((char, i) => ({ char, place: props.value.length - i, digit: DIGITS.indexOf(char), cents: i >= cut.value })));

// Money on the stage gets smaller type when it is longer. These are the widths of its
// parts in em of this font: MYR with the gap after it, a digit in its slot, a comma, and
// the point with the two cents. Measure again when the font or the slot changes.
const WIDE = { label: 0.92, digit: 0.655, comma: 0.29, cents: 0.75 };
const fit = computed(() => {
    const commas = props.value.split(',').length - 1;
    const digits = props.value.length - 3 - commas;
    return Math.floor((980 / (WIDE.label + digits * WIDE.digit + commas * WIDE.comma + WIDE.cents)) * 10) / 100;
});

const rolled = ref(props.look === 'page');
onMounted(() => requestAnimationFrame(() => (rolled.value = true)));
</script>

<template>
    <span :class="look === 'stage' ? '@container block w-full' : 'inline-block'">
        <span
            class="flex items-baseline leading-none font-bold tabular-nums"
            :class="{
                'text-[min(var(--most,3.25rem),calc(var(--fit)*1cqw))]': look === 'stage',
                'text-[1.75rem] lg:text-[2.25rem]': look === 'page',
            }"
            :style="look === 'stage' ? { '--fit': fit } : undefined"
        >
            <span v-if="look === 'stage'" class="mr-[0.36em] text-[0.3em] font-semibold text-ink-muted">MYR</span>
            <span v-else-if="look === 'page'" class="mr-[0.45em] text-[0.5em] font-semibold text-muted-foreground">MYR</span>
            <span class="sr-only">{{ value }}</span>
            <span aria-hidden="true" class="flex items-baseline">
                <template v-for="(c, i) in chars" :key="c.place">
                    <span v-if="c.digit < 0" :class="{ 'text-[0.46em] text-ink-muted': c.cents }">{{ c.char }}</span>
                    <!-- Every slot is as wide as a zero, and so is every digit of this font. The digits after one that rolls stay where they are. -->
                    <span v-else class="relative inline-block w-[1ch] overflow-y-clip text-center" :class="{ 'text-[0.46em] text-ink-muted': c.cents }">
                        <span class="invisible">{{ c.char }}</span>
                        <span
                            class="absolute inset-x-0 top-0 flex flex-col items-center transition-transform duration-900 ease-(--ease-out)"
                            :style="{ transform: `translateY(-${rolled ? c.digit : 0}em)`, transitionDelay: `${i * 45}ms` }"
                        >
                            <span v-for="d in DIGITS" :key="d" class="block h-[1em]">{{ d }}</span>
                        </span>
                    </span>
                </template>
            </span>
        </span>
    </span>
</template>
