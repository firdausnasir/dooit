<script setup lang="ts">
// One month, and Home too: Home is the newest month. Moving to another month keeps this
// page where it is, so the number rolls on, the tiles move to their new places, the light
// changes colour, and nothing else moves.
import { Head, router, usePage } from '@inertiajs/vue3';
import { ArrowRight, CloudOff } from '@lucide/vue';
import { computed } from 'vue';
import Eyes from '@/components/Eyes.vue';
import MonthStage from '@/components/MonthStage.vue';
import Mosaic from '@/components/Mosaic.vue';
import Wallet from '@/components/Wallet.vue';
import { show } from '@/lib/dialogs';
import { waiting } from '@/lib/files';
import { plural } from '@/lib/text';
import type { Month, MonthRow, Usual, Year } from '@/types';

defineProps<{ month: Month; months: MonthRow[]; year: Year | null; usual: Usual | null }>();

const page = usePage();
const home = computed(() => page.url.split('?')[0] === '/');
const name = computed(() => page.props.auth?.user?.name.split(' ')[0]);
const questions = computed(() => page.props.questions.length + waiting.value);
const saved = computed(() => {
    if (!page.props.offline) return '';
    return new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Kuala_Lumpur', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(page.props.offline);
});
</script>

<template>
    <Head :title="home ? 'Home' : month.name" />
    <div class="space-y-4 lg:space-y-6">
        <MonthStage :month="month" :months="months" :year="year" :usual="usual" :greeting="home && name ? `Hi ${name}` : undefined" class="animate-rise" />

        <!-- What the app has to say, on every month alike. -->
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
            class="press flex w-full animate-rise items-center gap-4 rounded-[1.75rem] bg-primary py-3.5 pr-5 pl-4 text-left text-primary-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            @click="show({ kind: 'add' })"
        >
            <span class="grid h-12 shrink-0 place-items-center rounded-full bg-ink px-3 text-[1.15rem]"><Eyes /></span>
            <span class="flex-1">
                <span class="block text-lg leading-tight font-bold">Dooit has {{ plural(questions, 'question') }} for you</span>
                <span class="block text-[13px] opacity-75">Your answers change the totals</span>
            </span>
            <ArrowRight class="size-5" aria-hidden="true" />
        </button>

        <!-- One column that is as wide as the screen and no wider, whatever is in it. -->
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-12 lg:gap-6 *:animate-rise">
            <Mosaic :month="month" class="lg:col-span-8" />
            <Wallet :month="month" class="lg:col-span-4" />
        </div>
    </div>
</template>
