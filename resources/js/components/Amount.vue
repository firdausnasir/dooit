<script setup lang="ts">
// The big number. Each digit rolls into place like a counter, and rolls on to the next
// month's digit when the month changes. The text itself is what the server sent: nothing
// here does arithmetic on money.
import { computed, onMounted, ref } from 'vue';

const props = defineProps<{ value: string; hero?: boolean }>();

const DIGITS = '0123456789';
const cut = computed(() => {
    const at = props.value.lastIndexOf('.');
    return at < 0 ? props.value.length : at;
});
const chars = computed(() => [...props.value].map((char, i) => ({ char, digit: DIGITS.indexOf(char), cents: i >= cut.value })));

// The stage gives the number all the room it has, so a longer number gets smaller type.
const fit = computed(() => ({ 8: 34, 9: 29, 10: 25, 11: 23 })[props.value.length] ?? (props.value.length < 8 ? 38 : 20));

const rolled = ref(false);
onMounted(() => requestAnimationFrame(() => (rolled.value = true)));
</script>

<template>
    <p
        class="flex items-baseline gap-[0.16em] font-display leading-none font-extrabold tracking-[-0.04em] [font-stretch:88%]"
        :class="hero ? 'text-[clamp(3rem,calc(var(--fit)*1cqw),10.5rem)]' : 'text-5xl sm:text-6xl'"
        :style="{ '--fit': fit }"
    >
        <span class="font-mono text-[0.22em] font-medium tracking-normal opacity-60 [font-stretch:100%]">RM</span>
        <span class="sr-only">{{ value }}</span>
        <span aria-hidden="true" class="flex items-baseline">
            <template v-for="(c, i) in chars" :key="`${chars.length}-${i}`">
                <span v-if="c.digit < 0" :class="{ 'text-[0.46em] opacity-55': c.cents }">{{ c.char }}</span>
                <!-- The slot is as wide as its own digit, so the number is spaced like text. -->
                <span v-else class="relative inline-block overflow-y-clip" :class="{ 'text-[0.46em] opacity-55': c.cents }">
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
