<script setup lang="ts">
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { act } from '@/lib/act';
import { choose } from '@/lib/dialogs';
import { iconOf } from '@/lib/icons';
import type { Shop } from '@/types';

const props = defineProps<{ shops: Shop[]; categories: string[] }>();
const url = '/settings/shops';
const pick = (s: Shop) =>
    choose({
        title: 'Change category',
        text: s.name,
        value: s.category,
        options: [...props.categories.filter((c) => c !== s.usual).map((c) => ({ value: c, title: c })), { value: '', title: 'Undo my choice', small: `Back to ${s.usual}` }],
        onPick: (category) => act({ method: 'put', url, data: { id: s.id, category } }, { method: 'put', url, data: { id: s.id, category: s.category } }),
    });
</script>

<template>
    <PageHeader title="Shop categories" back="/settings" />
    <Empty v-if="!shops.length" text="Nothing here." />
    <Rows v-else class="mx-auto max-w-2xl">
        <Row v-for="s in shops" :key="s.id" chevron :icon="iconOf(s.category)" :title="s.name" :small="`Usually ${s.usual}`" :value="s.category" @press="pick(s)" />
    </Rows>
</template>
