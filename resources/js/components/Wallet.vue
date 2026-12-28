<script setup lang="ts">
// Who paid: the cards of the month as a list, the one that paid most first. A list
// reads the same with two cards and with twenty. It shows the first few, and every card
// that needs a look however little went on it.
import { CreditCard } from '@lucide/vue';
import { computed, ref } from 'vue';
import Entry from '@/components/Entry.vue';
import { monthPath, plural } from '@/lib/text';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();

const FIRST = 5;
const all = ref(false);
const listed = computed(() => {
    const cards = props.month.cards;
    return all.value || cards.length <= FIRST + 1 ? cards : cards.filter((c, i) => i < FIRST || c.missing || c.differs);
});
</script>

<template>
    <section v-if="month.cards.length" class="panel p-4 sm:p-6">
        <header class="mb-4 flex items-baseline justify-between gap-3 px-1">
            <h2 class="font-display text-xl font-bold tracking-tight sm:text-2xl">Who paid</h2>
            <span class="eyebrow">{{ plural(month.cards.length, 'card') }}</span>
        </header>
        <ul>
            <Entry
                v-for="c in listed"
                :key="c.id"
                :to="monthPath(month.ref, 'card', c.id)"
                :icon="CreditCard"
                :title="c.name"
                :small="c.line"
                :value="c.amount || '–'"
                :flag="c.missing ? 'Missing' : c.differs ? 'Check' : undefined"
            />
            <Entry v-if="listed.length < month.cards.length" :title="`Show all ${month.cards.length}`" class="font-semibold" @press="all = true" />
        </ul>
    </section>
</template>
