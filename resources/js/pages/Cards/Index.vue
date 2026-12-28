<script setup lang="ts">
import { computed } from 'vue';
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { cardIcon } from '@/lib/icons';
import { pathOf } from '@/lib/text';
import type { Card } from '@/types';

const props = defineProps<{ cards: Card[] }>();
const groups = computed(() => [
    { title: undefined, cards: props.cards.filter((c) => c.inUse) },
    { title: 'Not in use', cards: props.cards.filter((c) => !c.inUse) },
]);
</script>

<template>
    <PageHeader title="Cards" />
    <Empty v-if="!cards.length" title="No cards yet" text="A card appears here when you add its first statement." />
    <div class="mx-auto max-w-2xl space-y-6">
        <template v-for="g in groups" :key="g.title">
            <Rows v-if="g.cards.length" :title="g.title">
                <Row
                    v-for="c in g.cards"
                    :key="c.id"
                    :to="pathOf('cards', c.id)"
                    :icon="cardIcon(c.kind)"
                    :title="c.name"
                    :small="c.line"
                    :tag="c.missing ? 'Missing' : c.differs ? 'Check' : null"
                />
            </Rows>
        </template>
    </div>
</template>
