<script setup lang="ts">
import Band from '@/components/Band.vue';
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
    <div class="mx-auto max-w-2xl space-y-6">
        <Band label="Your choices">
            Shops <span class="text-mood">you</span> moved.
            <template #below>
                <template v-if="shops.length">Every purchase from a shop here goes to the category you chose.</template>
                <template v-else>None yet. Press a transaction to change its category, and its shop shows up here.</template>
            </template>
        </Band>
        <Rows v-if="shops.length">
            <Row
                v-for="s in shops"
                :key="s.id"
                chevron
                :icon="iconOf(s.category)"
                :group="s.category"
                :title="s.name"
                :small="`Usually ${s.usual}`"
                :value="s.category"
                @press="pick(s)"
            />
        </Rows>
    </div>
</template>
