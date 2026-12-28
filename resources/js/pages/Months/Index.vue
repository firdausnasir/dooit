<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { ArrowRight, CloudOff } from '@lucide/vue';
import { computed } from 'vue';
import Logo from '@/components/Logo.vue';
import MonthDetails from '@/components/MonthDetails.vue';
import MonthHero from '@/components/MonthHero.vue';
import MonthsChart from '@/components/MonthsChart.vue';
import MonthsLedger from '@/components/MonthsLedger.vue';
import PageHeader from '@/components/PageHeader.vue';
import Welcome from '@/components/Welcome.vue';
import { show } from '@/lib/dialogs';
import { waiting } from '@/lib/files';
import { Ask } from '@/lib/icons';
import { plural } from '@/lib/text';
import type { Month, MonthRow } from '@/types';

const props = defineProps<{
    months: MonthRow[];
    years: { year: string; total: string }[];
    last12: { total: string; average: string; months: number; full: number } | null;
    open: Month | null;
}>();

const page = usePage();
const name = computed(() => page.props.auth?.user?.name.split(' ')[0]);
const questions = computed(() => page.props.questions.length + waiting.value);
const saved = computed(() => {
    if (!page.props.offline) return '';
    return new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Kuala_Lumpur', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(page.props.offline);
});
const year = computed(() => props.years[0]);
</script>

<template>
    <PageHeader title="Home" wide quiet>
        <template #title><Logo class="lg:hidden" /><span class="max-lg:sr-only">Home</span></template>
    </PageHeader>

    <Welcome v-if="!months.length" :name="name" class="lg:pt-10" />
    <div v-else class="space-y-4 lg:space-y-5 lg:pt-10">
        <p class="animate-rise px-1 font-display text-[28px] leading-tight font-bold tracking-tight lg:text-4xl">
            <template v-if="name">Hi {{ name }}. </template><span class="text-muted-foreground">Here is where the duit went.</span>
        </p>

        <button
            v-if="saved"
            type="button"
            class="press flex w-full items-center gap-3 rounded-2xl bg-card px-4 py-3 text-left ring-1 ring-border/70 outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            @click="router.reload()"
        >
            <CloudOff class="size-5 text-muted-foreground" aria-hidden="true" />
            <span class="flex-1"><span class="block font-medium">Offline</span><span class="block text-[13px] text-muted-foreground">Saved {{ saved }}</span></span>
            <span class="text-sm font-semibold">Try again</span>
        </button>
        <button
            v-if="questions"
            type="button"
            class="press flex w-full animate-rise items-center gap-3 rounded-2xl bg-neon px-4 py-3 text-left text-neon-foreground ring-1 ring-neon-edge outline-none ring-inset focus-visible:ring-3 focus-visible:ring-ring/50"
            @click="show({ kind: 'add' })"
        >
            <component :is="Ask" class="size-6" aria-hidden="true" />
            <span class="flex-1">
                <span class="block font-display text-lg leading-tight font-bold">{{ plural(questions, 'question') }} for you</span>
                <span class="block text-[13px] opacity-75">Your answers change the totals</span>
            </span>
            <ArrowRight class="size-5" aria-hidden="true" />
        </button>

        <div class="grid items-start gap-4 lg:grid-cols-12 lg:gap-5">
            <div class="space-y-4 lg:col-span-7 lg:space-y-5">
                <MonthHero v-if="open" :month="open" class="animate-rise" />
                <div v-if="open" class="grid items-start gap-4 sm:grid-cols-2 lg:gap-5 *:animate-rise *:first:sm:col-span-2">
                    <MonthDetails :month="open" />
                    <section v-if="year" class="rounded-3xl bg-neon p-5 text-neon-foreground ring-1 ring-neon-edge ring-inset">
                        <h2 class="eyebrow text-neon-foreground/70">{{ year.year }} so far</h2>
                        <p class="mt-2 font-display text-4xl font-extrabold tracking-tight tabular-nums">{{ year.total }}</p>
                        <p v-if="last12?.average" class="mt-2 text-sm text-neon-foreground/75">{{ last12.average }} a month, on average</p>
                    </section>
                </div>
            </div>
            <div class="space-y-4 lg:col-span-5 lg:space-y-5 *:animate-rise">
                <MonthsChart v-if="last12 && months.length > 1" :months="months" :total="last12.total" :average="last12.average" :current="open?.ref" />
                <MonthsLedger :months="months" :years="years" :current="open?.ref" />
            </div>
        </div>
    </div>
</template>
