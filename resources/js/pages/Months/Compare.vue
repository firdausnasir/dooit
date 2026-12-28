<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { monthPath } from '@/lib/text';
import type { Compare, Month } from '@/types';

defineProps<{ month: Month & { compare: Compare } }>();
</script>

<template>
    <PageHeader title="Compared" :small="month.name" :back="monthPath(month.ref)" />
    <div class="mx-auto max-w-2xl space-y-6">
        <Rows>
            <Row :title="month.name" :value="month.compare.now" />
            <Row :title="month.compare.with" :value="month.compare.was" />
        </Rows>
        <Rows title="By card">
            <Row v-for="c in month.compare.cards" :key="c.id" :title="c.name" :small="`${c.line}. ${c.text}`" :value="c.diff || 'Left out'" />
        </Rows>
    </div>
</template>
