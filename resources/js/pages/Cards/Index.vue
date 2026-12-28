<script setup lang="ts">
// Every card and account that Dooit knows, as a list. The ones that need a statement come
// first, because that is what this page is opened for. A list reads the same with two
// cards and with twenty. Dooit says in one sentence whether any of them needs a look.
import { CreditCard, Landmark } from '@lucide/vue';
import { computed } from 'vue';
import Band from '@/components/Band.vue';
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { pathOf, plural } from '@/lib/text';
import type { Card } from '@/types';

const props = defineProps<{ cards: Card[] }>();
const flag = (c: Card) => (c.missing ? 'Missing' : c.differs ? 'Check' : null);
const groups = computed(() => [
    { title: 'Needs a look', cards: props.cards.filter((c) => c.inUse && flag(c)) },
    { title: 'Up to date', cards: props.cards.filter((c) => c.inUse && !flag(c)) },
    { title: 'Not in use', cards: props.cards.filter((c) => !c.inUse) },
]);
const look = computed(() => groups.value[0].cards.length);
</script>

<template>
    <PageHeader title="Cards" />
    <Empty v-if="!cards.length" title="No cards yet" text="A card appears here when you add its first statement." />
    <Split v-else>
        <template #aside>
            <Band :label="plural(cards.length, 'card')" :mood="look ? 'more' : 'less'">
                <template v-if="look"><span class="text-mood">{{ look }} {{ look === 1 ? 'needs' : 'need' }}</span> a look.</template>
                <template v-else>All <span class="text-mood">up to date</span>.</template>
                <template #below>
                    <template v-if="look">A statement is missing, or a total differs from its PDF. Open the card to see which.</template>
                    <template v-else>Every card in use has its newest statement.</template>
                </template>
            </Band>
        </template>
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
    </Split>
</template>
