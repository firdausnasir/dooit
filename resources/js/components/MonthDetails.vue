<script setup lang="ts">
// What a month is made of. Home shows it for the newest month.
import { ArrowRightLeft, FileText, List, TriangleAlert } from '@lucide/vue';
import { computed, ref } from 'vue';
import Amount from '@/components/Amount.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { iconOf } from '@/lib/icons';
import { monthPath } from '@/lib/text';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();
const FIRST = 6;
const all = ref(false);
const categories = computed(() => (all.value || props.month.categories.length <= FIRST + 1 ? props.month.categories : props.month.categories.slice(0, FIRST)));
const to = (...parts: (string | number)[]) => monthPath(props.month.ref, ...parts);
const compared = computed(() => {
    const c = props.month.compare;
    if (!c) return null;
    if (c.diff === 'Same') return { title: `Same as ${c.with}`, small: null };
    return { title: c.diff, small: `than ${c.with}${c.whole ? '' : ', same days'}` };
});
</script>

<template>
    <div class="space-y-6">
        <div class="overflow-hidden rounded-2xl bg-card shadow-xs">
            <div class="space-y-3 px-4 pt-6 pb-5">
                <Amount :value="month.total" />
                <p class="text-sm text-muted-foreground">{{ month.span }}{{ month.status === 'full' ? ' · Complete' : '' }}</p>
            </div>
            <Rows class="border-t [&>ul]:rounded-none [&>ul]:shadow-none">
                <Row
                    v-if="month.status !== 'full'"
                    :to="to('statements')"
                    :icon="month.status === 'missing' ? TriangleAlert : FileText"
                    :look="month.status === 'missing'"
                    :title="month.title"
                    :small="month.note"
                />
                <Row v-if="compared" :to="to('compare')" :icon="ArrowRightLeft" :title="compared.title" :small="compared.small" />
                <Row :to="to('all')" :icon="List" title="All transactions" />
            </Rows>
        </div>
        <Rows v-if="month.cards.length" title="By card">
            <Row
                v-for="c in month.cards"
                :key="c.id"
                :to="to('card', c.id)"
                :title="c.name"
                :small="c.line"
                :tag="c.missing ? 'Missing' : c.differs ? 'Check' : null"
                :value="c.amount || '–'"
            />
        </Rows>
        <Rows v-if="categories.length" title="By category">
            <Row v-for="c in categories" :key="c.name" :to="to('category', c.name)" :icon="iconOf(c.name)" :title="c.name" :value="c.amount" :share="c.share" />
            <Row v-if="categories.length < month.categories.length" :title="`Show all ${month.categories.length}`" class="font-semibold text-primary" @press="all = true" />
        </Rows>
    </div>
</template>
