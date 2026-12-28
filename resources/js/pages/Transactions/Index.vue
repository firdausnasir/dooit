<script setup lang="ts">
import { InfiniteScroll, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import Amount from '@/components/Amount.vue';
import Empty from '@/components/Empty.vue';
import Lines from '@/components/Lines.vue';
import PageHeader from '@/components/PageHeader.vue';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { show } from '@/lib/dialogs';
import { monthPath } from '@/lib/text';
import type { Card, Transactions } from '@/types';

const props = defineProps<{
    month: { ref: string; name: string };
    card: Card | null;
    category: string;
    categories: string[];
    list: Transactions;
    left?: Transactions; // the ones that are not counted, once they are asked for
}>();

const title = computed(() => props.card?.name ?? (props.category || 'All transactions'));
const small = computed(() => (props.card ? `${props.card.line}, ${props.month.name}` : props.month.name));

const showLeft = ref(false);
const busy = ref(false);
function loadLeft(leftAfter = '') {
    showLeft.value = true;
    router.reload({ only: ['left'], data: leftAfter ? { leftAfter } : {}, preserveUrl: true, onStart: () => (busy.value = true), onFinish: () => (busy.value = false) });
}
// A change brings the page again without them.
watch(
    () => props.left,
    (now) => {
        if (showLeft.value && !now && props.list.out) loadLeft();
    },
);
</script>

<template>
    <PageHeader :title="title" :small="small" :back="monthPath(month.ref)">
        <template v-if="card" #action><Button variant="secondary" class="rounded-full" @click="show({ kind: 'card', card })">Edit</Button></template>
    </PageHeader>
    <div class="mx-auto max-w-2xl space-y-6">
        <Amount class="px-4 py-3" :value="list.total" />
        <InfiniteScroll v-if="list.rows.length" data="list" only-next preserve-url :buffer="600">
            <Lines :rows="list.rows" :categories="categories" :has-card="!!card" :has-category="!!category" />
            <template #next="{ loading, fetch, hasMore }">
                <Button v-if="hasMore" variant="secondary" size="lg" class="mt-4 w-full" :disabled="loading" @click="fetch"><Spinner v-if="loading" />Show more</Button>
            </template>
        </InfiniteScroll>
        <Empty v-else text="Nothing here." />
        <section v-if="list.out" class="space-y-3">
            <h2 class="px-4 text-base font-bold">Not counted</h2>
            <Lines v-if="left" :rows="left.rows" :categories="categories" :has-card="!!card" :has-category="!!category" />
            <Button v-if="!left || left.next" variant="secondary" size="lg" class="w-full" :disabled="busy" @click="loadLeft(left?.next)">
                <Spinner v-if="busy" />{{ left ? 'Show more' : `Show ${list.out}` }}
            </Button>
        </section>
    </div>
</template>
