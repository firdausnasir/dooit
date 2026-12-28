<script setup lang="ts">
import { Head, router, usePage } from '@inertiajs/vue3';
import { ArrowRight, CloudOff } from '@lucide/vue';
import { computed } from 'vue';
import Eyes from '@/components/Eyes.vue';
import MonthsHistory from '@/components/MonthsHistory.vue';
import MonthStage from '@/components/MonthStage.vue';
import Mosaic from '@/components/Mosaic.vue';
import Wallet from '@/components/Wallet.vue';
import Welcome from '@/components/Welcome.vue';
import { show } from '@/lib/dialogs';
import { waiting } from '@/lib/files';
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
    <Head title="Home" />
    <h1 tabindex="-1" class="sr-only outline-none">Home</h1>

    <Welcome v-if="!months.length" :name="name" />
    <div v-else class="space-y-4 lg:space-y-6">
        <p class="voice hidden animate-rise px-2 text-5xl leading-none lg:block">
            <template v-if="name">Hi {{ name }}. </template><span class="text-muted-foreground">Here is where the duit went.</span>
        </p>
        <MonthStage v-if="open" :month="open" :months="months" :name="name" home class="animate-rise" />

        <button
            v-if="saved"
            type="button"
            class="panel press flex w-full items-center gap-3 px-4 py-3 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            @click="router.reload()"
        >
            <CloudOff class="size-5 text-muted-foreground" aria-hidden="true" />
            <span class="flex-1"><span class="block font-medium">Offline</span><span class="block text-[13px] text-muted-foreground">Saved {{ saved }}</span></span>
            <span class="text-sm font-semibold">Try again</span>
        </button>
        <button
            v-if="questions"
            type="button"
            class="press flex w-full animate-rise items-center gap-4 rounded-[1.75rem] bg-neon py-3.5 pr-5 pl-4 text-left text-neon-foreground ring-1 ring-neon-edge outline-none ring-inset focus-visible:ring-3 focus-visible:ring-ring/50"
            @click="show({ kind: 'add' })"
        >
            <span class="grid h-12 shrink-0 place-items-center rounded-full bg-neon-foreground px-3 text-[1.15rem]"><Eyes /></span>
            <span class="flex-1">
                <span class="block font-display text-lg leading-tight font-bold">Dooit has {{ plural(questions, 'question') }} for you</span>
                <span class="block text-[13px] opacity-75">Your answers change the totals</span>
            </span>
            <ArrowRight class="size-5" aria-hidden="true" />
        </button>

        <div v-if="open" class="grid gap-4 lg:grid-cols-12 lg:gap-6 *:animate-rise">
            <Mosaic :month="open" class="lg:col-span-8" />
            <div class="space-y-4 lg:col-span-4 lg:space-y-6">
                <Wallet :month="open" />
                <div class="grid grid-cols-2 gap-4 lg:gap-6">
                    <section v-if="year" class="rounded-[1.75rem] bg-neon p-4 text-neon-foreground ring-1 ring-neon-edge ring-inset sm:p-5" :class="{ 'col-span-2': !last12 }">
                        <h2 class="eyebrow text-neon-foreground/70">{{ year.year }} so far</h2>
                        <p class="mt-3 font-display text-[clamp(1.35rem,6.4vw,1.75rem)] leading-none font-extrabold tracking-tight tabular-nums [font-stretch:85%] lg:text-2xl">
                            {{ year.total }}
                        </p>
                        <p class="mt-2 text-[13px] text-neon-foreground/75">Every month of it, added up</p>
                    </section>
                    <section v-if="last12" class="panel p-4 sm:p-5">
                        <h2 class="eyebrow">A usual month</h2>
                        <p class="mt-3 font-display text-[clamp(1.35rem,6.4vw,1.75rem)] leading-none font-extrabold tracking-tight tabular-nums [font-stretch:85%] lg:text-2xl">
                            {{ last12.average || '–' }}
                        </p>
                        <p class="mt-2 text-[13px] text-muted-foreground">
                            {{ last12.average ? `Average of ${plural(last12.full, 'complete month')}` : 'After the first complete month' }}
                        </p>
                    </section>
                </div>
            </div>
        </div>
        <MonthsHistory :months="months" :years="years" :current="open?.ref" class="animate-rise" />
    </div>
</template>
