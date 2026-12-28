<script setup lang="ts">
import { InfiniteScroll, router } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import Amount from '@/components/Amount.vue';
import Empty from '@/components/Empty.vue';
import Lines from '@/components/Lines.vue';
import PageHeader from '@/components/PageHeader.vue';
import PayCard from '@/components/PayCard.vue';
import Split from '@/components/Split.vue';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { show } from '@/lib/dialogs';
import { iconOf } from '@/lib/icons';
import { monthPath, sharedName } from '@/lib/text';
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
        <template v-if="card" #action><Button variant="secondary" size="lg" class="h-11 px-5" @click="show({ kind: 'card', card })">Edit</Button></template>
    </PageHeader>
    <Split>
        <template #aside>
            <!-- What was pressed to get here has grown into the top of the page. -->
            <div v-if="card" class="max-lg:mx-auto max-lg:max-w-md" :style="{ viewTransitionName: sharedName('card', card.id) }">
                <PayCard :name="card.name" :line="card.line" :amount="list.total" :account="card.kind === 'account'" />
            </div>
            <section v-else-if="category" class="rounded-[2rem] bg-ink p-5 text-ink-foreground sm:p-7" :style="{ viewTransitionName: sharedName('group', category) }">
                <span class="grid size-11 place-items-center rounded-2xl bg-white/10"><component :is="iconOf(category)" class="size-5.5" aria-hidden="true" /></span>
                <p class="mt-7 text-[11px] font-medium tracking-[0.1em] uppercase opacity-70">{{ category }} in {{ month.name }}</p>
                <Amount class="mt-2 text-6xl!" :value="list.total" />
            </section>
            <section v-else class="stage rounded-[2rem] p-5 sm:p-7" :style="{ viewTransitionName: 'stage' }">
                <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
                <p class="eyebrow text-ink-muted">Everything in {{ month.name }}</p>
                <Amount class="mt-7 text-6xl!" :value="list.total" />
            </section>
        </template>

        <InfiniteScroll v-if="list.rows.length" data="list" only-next preserve-url :buffer="600">
            <Lines :rows="list.rows" :categories="categories" :has-card="!!card" :has-category="!!category" />
            <template #next="{ loading, fetch, hasMore }">
                <Button v-if="hasMore" variant="secondary" size="lg" class="mt-4 w-full" :disabled="loading" @click="fetch"><Spinner v-if="loading" />Show more</Button>
            </template>
        </InfiniteScroll>
        <Empty v-else text="Nothing here." />
        <section v-if="list.out" class="space-y-3">
            <h2 class="px-4 text-xl font-bold">Not counted</h2>
            <Lines v-if="left" :rows="left.rows" :categories="categories" :has-card="!!card" :has-category="!!category" />
            <Button v-if="!left || left.next" variant="secondary" size="lg" class="w-full" :disabled="busy" @click="loadLeft(left?.next)">
                <Spinner v-if="busy" />{{ left ? 'Show more' : `Show ${list.out}` }}
            </Button>
        </section>
    </Split>
</template>
