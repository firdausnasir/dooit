<script setup lang="ts">
import { router, usePage } from '@inertiajs/vue3';
import { CloudOff } from '@lucide/vue';
import { computed } from 'vue';
import Empty from '@/components/Empty.vue';
import Logo from '@/components/Logo.vue';
import MonthDetails from '@/components/MonthDetails.vue';
import MonthsChart from '@/components/MonthsChart.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { show } from '@/lib/dialogs';
import { waiting } from '@/lib/files';
import { Ask } from '@/lib/icons';
import { monthPath, plural } from '@/lib/text';
import type { Month, MonthRow } from '@/types';

const props = defineProps<{
    months: MonthRow[];
    years: { year: string; total: string }[];
    last12: { total: string; average: string; months: number; full: number } | null;
    open: Month | null;
}>();

const page = usePage();
const questions = computed(() => page.props.questions.length + waiting.value);
const byYear = computed(() => props.years.map((y) => ({ ...y, months: props.months.filter((m) => m.year === y.year) })));
const saved = computed(() => {
    if (!page.props.offline) return '';
    return new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Kuala_Lumpur', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(page.props.offline);
});
</script>

<template>
    <PageHeader title="Home" wide>
        <template #title><Logo class="lg:hidden" /><span class="max-lg:sr-only">Home</span></template>
    </PageHeader>
    <div class="space-y-6">
        <Rows v-if="saved || questions">
            <Row v-if="saved" :icon="CloudOff" title="Offline" :small="`Saved ${saved}`" value="Try again" @press="router.reload()" />
            <Row
                v-if="questions"
                :icon="Ask"
                look
                chevron
                :title="`${plural(questions, 'question')} for you`"
                small="Your answers change the totals"
                @press="show({ kind: 'add' })"
            />
        </Rows>
        <Empty v-if="!months.length" title="Add your first statement" text="Choose the PDFs from your bank. Dooit adds up what you spent each month." />
        <div v-else class="grid items-start gap-6 lg:grid-cols-2">
            <section v-if="open" aria-labelledby="open-month">
                <h2 id="open-month" class="mb-2 px-4 text-sm font-semibold text-muted-foreground">{{ open.name }}</h2>
                <MonthDetails :month="open" />
            </section>
            <div class="space-y-6 lg:pt-7">
                <MonthsChart v-if="last12 && months.length > 1" :months="months" :total="last12.total" :average="last12.average" />
                <Rows v-for="y in byYear" :key="y.year">
                    <template #title>
                        <span class="flex-1">{{ y.year }}</span>
                        <span class="text-foreground tabular-nums">{{ y.total }}</span>
                    </template>
                    <Row v-for="m in y.months" :key="m.ref" :to="monthPath(m.ref)" :title="m.short" :small="m.status === 'full' ? null : m.label" :value="m.total" />
                </Rows>
            </div>
        </div>
    </div>
</template>
