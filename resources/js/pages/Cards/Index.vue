<script setup lang="ts">
// Every card and account that Dooit knows, as a list. The ones that need a statement come
// first, because that is what this page is opened for. A list reads the same with two
// cards and with twenty.
import { CreditCard, Landmark } from '@lucide/vue';
import { computed } from 'vue';
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { pathOf } from '@/lib/text';
import type { Card } from '@/types';

const props = defineProps<{ cards: Card[] }>();
const flag = (c: Card) => (c.missing ? 'Missing' : c.differs ? 'Check' : null);
const groups = computed(() => [
    { title: 'Needs a look', cards: props.cards.filter((c) => c.inUse && flag(c)) },
    { title: 'Up to date', cards: props.cards.filter((c) => c.inUse && !flag(c)) },
    { title: 'Not in use', cards: props.cards.filter((c) => !c.inUse) },
]);
</script>

<template>
    <PageHeader title="Cards" />
    <Empty v-if="!cards.length" title="No cards yet" text="A card appears here when you add its first statement." />
    <div class="mx-auto max-w-2xl space-y-6">
        <template v-for="g in groups" :key="g.title">
            <Rows v-if="g.cards.length" :title="g.title" class="animate-rise">
                <Row
                    v-for="c in g.cards"
                    :key="c.id"
                    :to="pathOf('cards', c.id)"
                    :icon="c.kind === 'account' ? Landmark : CreditCard"
                    :title="c.name"
                    :small="`${c.line}. ${c.text}`"
                    :tag="flag(c)"
                />
            </Rows>
        </template>
    </div>
</template>
