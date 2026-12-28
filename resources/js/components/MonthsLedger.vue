<script setup lang="ts">
// Every month, year by year. The bar is the month next to the most expensive one.
import { computed } from 'vue';
import Entry from '@/components/Entry.vue';
import Tile from '@/components/Tile.vue';
import { monthPath } from '@/lib/text';
import type { MonthRow } from '@/types';

const props = defineProps<{ months: MonthRow[]; years: { year: string; total: string }[]; current?: string }>();
const byYear = computed(() => props.years.map((y) => ({ ...y, months: props.months.filter((m) => m.year === y.year) })));
</script>

<template>
    <Tile v-for="y in byYear" :key="y.year" :title="y.year" :aside="y.total">
        <ul>
            <Entry
                v-for="m in y.months"
                :key="m.ref"
                :to="monthPath(m.ref)"
                :title="m.short"
                :small="m.status === 'full' ? null : m.label"
                :value="m.total"
                :share="m.share"
                :marked="m.ref === current"
                even
            />
        </ul>
    </Tile>
</template>
