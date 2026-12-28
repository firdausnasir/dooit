<script setup lang="ts">
// Transactions, under the day they were made.
import { ArrowRightLeft } from '@lucide/vue';
import { computed } from 'vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { changeCategory } from '@/lib/categories';
import { iconOf } from '@/lib/icons';
import type { Transaction } from '@/types';

const props = defineProps<{ rows: Transaction[]; categories: string[]; hasCard?: boolean; hasCategory?: boolean }>();

const days = computed(() => {
    const out: { day: string; rows: Transaction[] }[] = [];
    for (const row of props.rows) {
        const last = out.at(-1);
        if (last?.day === row.day) last.rows.push(row);
        else out.push({ day: row.day, rows: [row] });
    }
    return out;
});
const small = (t: Transaction) => [props.hasCategory && t.text !== 'Refund' ? '' : t.text, props.hasCard ? '' : t.card].filter(Boolean).join(' · ');
</script>

<template>
    <div class="space-y-4">
        <Rows v-for="d in days" :key="d.day" :title="d.day">
            <template v-for="t in d.rows" :key="t.id">
                <Row v-if="t.group" :icon="iconOf(t.group)" :group="t.group" :title="t.title" :small="small(t)" :value="t.amount" @press="changeCategory(t, categories)" />
                <Row v-else :icon="ArrowRightLeft" :title="t.title" :small="small(t)" :value="t.amount" />
            </template>
        </Rows>
    </div>
</template>
