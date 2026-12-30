<script setup lang="ts">
// How many bills are left to tick, and the light that says how it stands. It is low, so
// that the bills under it are on the first screen of a phone. Every part is there in every
// state, so the stage is as high with 14 left as with none. The digits are set for the
// longest count of this cycle, so that 10 to 9 moves nothing. On a phone it is the top of
// the page, with the name and the button in the slot.
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import Logo from '@/components/Logo.vue';
import { wide } from '@/lib/wide';
import type { Hero, Left } from '@/types';

const props = defineProps<{ hero: Hero; left: Left }>();

// digits: the size of the number for one digit, for two and for three.
const LOOKS = {
    phone: {
        stage: '-mx-4 rounded-b-[2rem] px-4 pt-[max(0.5rem,env(safe-area-inset-top))] pb-6 sm:-mx-6 sm:px-6',
        body: 'mt-2 gap-4',
        digits: ['text-[6.5rem]', 'text-[6.5rem] max-[359px]:text-[5rem]', 'text-[4.5rem] max-[359px]:text-[3.5rem]'],
        words: 'text-[1.4rem]',
        line: 'text-[15px]',
        eyes: 'text-[3.25rem]',
    },
    wide: {
        stage: 'flex min-h-72 flex-col justify-between rounded-[2rem] p-8',
        body: 'mt-6 gap-6',
        digits: ['text-[8.5rem]', 'text-[7.5rem]', 'text-[6rem] xl:text-[7rem]'],
        words: 'text-[1.75rem]',
        line: 'text-[17px]',
        eyes: 'text-[4.5rem]',
    },
};
const look = computed(() => (wide.value ? LOOKS.wide : LOOKS.phone));
const digits = computed(() => look.value.digits[Math.min(Math.max(props.hero.digits, 1), 3) - 1]);
/** No amount is known at all. */
const unknown = computed(() => {
    if (!props.left.vary) return '';
    return props.hero.count === 1 ? 'The amount varies' : 'The amounts vary';
});
const counts = computed(() => ['left', 'soon', 'nothing'].includes(props.hero.kind));
</script>

<template>
    <section class="stage" :class="look.stage" :data-mood="hero.mood" :style="{ viewTransitionName: 'stage' }">
        <Aurora />
        <div v-if="!wide" class="flex h-16 items-center justify-between"><Logo /><slot /></div>
        <div v-else class="flex h-9 justify-end"><Eyes v-if="counts" class="text-[2.25rem]" /></div>

        <component :is="wide ? 'div' : 'h1'" tabindex="-1" class="flex items-center outline-none" :class="look.body">
            <span class="shrink-0 text-mood">
                <Amount v-if="counts" :value="String(hero.count)" look="count" class="-my-[0.1em] -ml-[0.04em]" :class="digits" />
                <Eyes v-else :class="look.eyes" />
            </span>
            <span class="block min-w-0 leading-snug font-medium text-ink-muted tabular-nums" :class="look.line">
                <span class="mb-0.5 block leading-[1.15] font-bold text-ink-foreground" :class="look.words">{{ hero.words[0] }} {{ counts ? hero.words[1] : '' }}</span>
                <span class="block min-h-[1.375em]">
                    <template v-if="hero.kind === 'none'">{{ hero.words[1] }}</template>
                    <b v-if="hero.lead" class="font-semibold text-ink-foreground">{{ hero.lead }}</b><template v-if="hero.lead && hero.line">, </template>{{ hero.line }}
                </span>
                <span class="block min-h-[1.375em]">
                    <b v-if="left.sum" class="font-semibold text-ink-foreground">MYR {{ left.sum }}</b> {{ left.sum ? left.vary : unknown }}
                </span>
            </span>
        </component>
    </section>
</template>
