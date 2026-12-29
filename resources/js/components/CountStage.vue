<script setup lang="ts">
// The hero of Dooit: how many bills are left to tick, and the light that says how it
// stands. Every part is there in every state, so the stage is as high with 14 left as
// with none. The digits are set for the longest count of this cycle, so that 10 to 9
// moves nothing. compact is the one beside the table on Bills, and holds the money too.
import { Plus } from '@lucide/vue';
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import LinkButton from '@/components/LinkButton.vue';
import Logo from '@/components/Logo.vue';
import { useOff } from '@/lib/offline';
import { wide } from '@/lib/wide';
import type { Hero, Left } from '@/types';

const props = defineProps<{ hero: Hero; left?: Left; compact?: boolean; toCome?: number }>();
const off = useOff();

// digits: the size of the number for one digit, for two and for three.
const LOOKS = {
    phone: {
        stage: '-mx-4 rounded-b-[2.25rem] px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-7 sm:-mx-6 sm:px-6',
        body: 'mt-5 flex items-end gap-5',
        box: 'h-[8.14rem]',
        digits: ['text-[11rem]', 'text-[8.25rem] max-[359px]:text-[6.5rem]', 'text-[5.25rem] max-[359px]:text-[4rem]'],
        words: 'text-[2rem]',
        line: 'mt-1.5 text-[15px]',
        eyes: 'text-[3.6rem]',
    },
    wide: {
        stage: 'flex min-h-150 flex-col justify-between rounded-[2.25rem] p-10',
        body: '',
        box: 'h-[15.54rem]',
        digits: ['text-[21rem]', 'text-[14rem] xl:text-[18rem]', 'text-[9.5rem] xl:text-[12rem]'],
        words: 'mt-12 text-[2.75rem]',
        line: 'mt-3 text-xl',
        eyes: 'text-[7rem] xl:text-[9rem]',
    },
    compact: {
        stage: 'flex min-h-95 flex-col justify-between rounded-[2.25rem] p-8',
        body: '',
        box: 'h-[8.14rem]',
        digits: ['text-[11rem]', 'text-[11rem]', 'text-[8rem]'],
        words: 'mt-9 text-[2rem]',
        line: 'mt-2 text-lg',
        eyes: 'text-[5rem]',
    },
};
const look = computed(() => LOOKS[props.compact ? 'compact' : wide.value ? 'wide' : 'phone']);
const digits = computed(() => look.value.digits[Math.min(Math.max(props.hero.digits, 1), 3) - 1]);
const counts = computed(() => props.hero.kind === 'left' || props.hero.kind === 'nothing');
</script>

<template>
    <section class="stage" :class="look.stage" :data-mood="hero.mood" :style="{ viewTransitionName: 'stage' }">
        <Aurora />
        <div class="flex h-11 items-center" :class="{ 'justify-end': wide }">
            <Logo v-if="!wide" />
            <Eyes v-else-if="hero.kind !== 'auto'" :class="compact ? 'text-[2.25rem]' : 'text-[2.75rem]'" />
        </div>

        <p v-if="hero.kind === 'none' && compact" class="text-[3.5rem] leading-[1.05] font-bold">What do you have to pay?</p>
        <div v-else-if="hero.kind === 'none'">
            <h1 tabindex="-1" class="mt-5 text-[2.5rem] leading-[1.05] font-bold outline-none lg:text-[4rem]">No bills yet</h1>
            <p class="mt-3 text-lg text-ink-muted">Add the first one.</p>
            <LinkButton href="/bills/create" variant="neon" size="xl" class="mt-6 w-full" :off="off">
                <Plus class="size-5" stroke-width="2.5" aria-hidden="true" />Add a bill
            </LinkButton>
        </div>
        <component :is="compact ? 'div' : 'h1'" v-else tabindex="-1" class="outline-none" :class="look.body">
            <span class="flex shrink-0 items-end text-mood" :class="look.box">
                <Amount v-if="counts" :value="String(hero.count)" look="count" class="-my-[0.13em]" :class="digits" />
                <Eyes v-else :class="look.eyes" />
            </span>
            <span class="block min-w-0 leading-[1.08] font-semibold" :class="look.words">
                {{ hero.words[0] }}<br v-if="!wide" />
                {{ hero.words[1] }}
                <span class="block min-h-[1.375em] leading-snug font-medium text-ink-muted" :class="look.line">
                    <b v-if="hero.lead" class="font-semibold text-ink-foreground">{{ hero.lead }}</b><template v-if="hero.lead && hero.line">, </template>{{ hero.line }}
                </span>
            </span>
            <span v-if="compact" class="mt-4 block min-h-7 text-lg text-ink-muted">
                <template v-if="hero.kind === 'left' && left"> <b v-if="left.sum" class="text-ink-foreground tabular-nums">MYR {{ left.sum }}</b> {{ left.vary }} </template>
                <template v-else-if="toCome">{{ toCome }} more will pay by themselves</template>
            </span>
        </component>
    </section>
</template>
