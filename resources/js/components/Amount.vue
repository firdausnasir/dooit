<script setup lang="ts">
// The big number. Each digit rolls into place like a counter, and rolls on to the next
// month's digit when the month changes. The text itself is what the server sent: nothing
// here does arithmetic on money.
import { computed, onMounted, ref } from 'vue';

// room is the longest number this one will ever be swapped for. The type is set for it,
// so the number is as large on one month as on the next.
const props = defineProps<{ value: string; hero?: boolean; room?: number }>();

const DIGITS = '0123456789';
const cut = computed(() => {
    const at = props.value.lastIndexOf('.');
    return at < 0 ? props.value.length : at;
});
const chars = computed(() => [...props.value].map((char, i) => ({ char, digit: DIGITS.indexOf(char), cents: i >= cut.value })));

// The stage gives the number all the room it has, so a longer number gets smaller type.
// These are the widths of its parts in em of this font, measured in the browser: RM with
// the gap after it, a digit in its slot, a comma, and the point with the two cents.
const WIDE = { label: 0.5, digit: 0.655, comma: 0.27, cents: 0.73 };
const fit = computed(() => {
    const length = Math.max(props.value.length, props.room ?? 0);
    const whole = Math.max(1, length - 3);
    const commas = Math.floor(whole / 4);
    const em = WIDE.label + (whole - commas) * WIDE.digit + commas * WIDE.comma + WIDE.cents;
    return Math.floor((97 / em) * 10) / 10;
});

const rolled = ref(false);
onMounted(() => requestAnimationFrame(() => (rolled.value = true)));
</script>

<template>
    <p
        class="flex items-baseline gap-[0.16em] leading-none font-bold tabular-nums"
        :class="hero ? 'text-[clamp(3rem,calc(var(--fit)*1cqw),10.5rem)]' : 'text-5xl sm:text-6xl'"
        :style="{ '--fit': fit }"
    >
        <span class="text-[0.22em] font-semibold tracking-normal opacity-60">RM</span>
        <span class="sr-only">{{ value }}</span>
        <span aria-hidden="true" class="flex items-baseline">
            <template v-for="(c, i) in chars" :key="`${chars.length}-${i}`">
                <span v-if="c.digit < 0" :class="{ 'text-[0.46em] opacity-55': c.cents }">{{ c.char }}</span>
                <!-- Every digit has a slot as wide as a zero, and in this font every digit is that wide. A digit rolls on in its place, and the digits after it stay where they are. -->
                <span v-else class="relative inline-block w-[1ch] overflow-y-clip text-center" :class="{ 'text-[0.46em] opacity-55': c.cents }">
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
    </p>
</template>
