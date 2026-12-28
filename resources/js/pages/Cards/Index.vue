<script setup lang="ts">
// The wallet: every card and account that Dooit knows, as the plastic it is.
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import PayCard from '@/components/PayCard.vue';
import { pathOf, sharedName } from '@/lib/text';
import type { Card } from '@/types';

const props = defineProps<{ cards: Card[] }>();
const groups = computed(() => [
    { title: undefined, cards: props.cards.filter((c) => c.inUse) },
    { title: 'Not in use', cards: props.cards.filter((c) => !c.inUse) },
]);
</script>

<template>
    <PageHeader title="Cards" wide />
    <Empty v-if="!cards.length" title="No cards yet" text="A card appears here when you add its first statement." />
    <div class="space-y-8">
        <template v-for="g in groups" :key="g.title">
            <section v-if="g.cards.length">
                <h2 v-if="g.title" class="eyebrow mb-3 px-1">{{ g.title }}</h2>
                <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 lg:gap-6">
                    <li v-for="(c, i) in g.cards" :key="c.id" class="animate-rise" :style="{ animationDelay: `${i * 60}ms` }">
                        <Link
                            :href="pathOf('cards', c.id)"
                            prefetch
                            view-transition
                            class="block rounded-[1.4rem] transition-transform duration-300 ease-(--ease-out) outline-none hover:-translate-y-1.5 focus-visible:ring-3 focus-visible:ring-ring/60"
                            :style="{ viewTransitionName: sharedName('card', c.id) }"
                        >
                            <PayCard
                                :id="c.id"
                                :name="c.name"
                                :line="c.line"
                                :account="c.kind === 'account'"
                                :resting="!c.inUse"
                                :tag="c.missing ? 'Missing' : c.differs ? 'Check' : null"
                            />
                        </Link>
                        <p class="mt-2 px-2 text-[13px] text-muted-foreground">{{ c.text }}</p>
                    </li>
                </ul>
            </section>
        </template>
    </div>
</template>
