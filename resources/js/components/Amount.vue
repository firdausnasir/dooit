<script setup lang="ts">
// The big number. Each digit rolls into place like a counter, and the text itself is
// what the server sent: nothing here does arithmetic on money.
import { computed, onMounted, ref } from 'vue';

const props = defineProps<{ value: string; hero?: boolean }>();

const DIGITS = '0123456789';
const cut = computed(() => {
    const at = props.value.lastIndexOf('.');
    return at < 0 ? props.value.length : at;
});
const chars = computed(() => [...props.value].map((char, i) => ({ char, digit: DIGITS.indexOf(char), cents: i >= cut.value })));

const rolled = ref(false);
onMounted(() => requestAnimationFrame(() => (rolled.value = true)));
</script>

<template>
    <p
        class="flex items-baseline gap-[0.18em] font-display leading-none font-extrabold tracking-[-0.035em]"
        :class="hero ? 'text-[clamp(3.25rem,15vw,5.5rem)] xl:text-[6.5rem]' : 'text-5xl'"
    >
        <span class="font-mono text-[0.26em] font-medium tracking-normal opacity-60">RM</span>
        <span class="sr-only">{{ value }}</span>
        <span aria-hidden="true" class="flex items-baseline">
            <template v-for="(c, i) in chars" :key="`${chars.length}-${i}`">
                <span v-if="c.digit < 0" :class="{ 'text-[0.5em] opacity-60': c.cents }">{{ c.char }}</span>
                <!-- The slot is as wide as its own digit, so the number is spaced like text. -->
                <span v-else class="relative inline-block overflow-y-clip" :class="{ 'text-[0.5em] opacity-60': c.cents }">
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
