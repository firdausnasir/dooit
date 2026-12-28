<script setup lang="ts">
// Who paid: the cards of the month as a stack in a wallet. Each card shows its top edge,
// with its name and what went on it, and the one in front shows its whole face.
import { Link } from '@inertiajs/vue3';
import PayCard from '@/components/PayCard.vue';
import { monthPath, plural, sharedName } from '@/lib/text';
import type { Month } from '@/types';

defineProps<{ month: Month }>();
</script>

<template>
    <section v-if="month.cards.length" class="panel p-4 sm:p-6">
        <header class="mb-4 flex items-baseline justify-between gap-3 px-1">
            <h2 class="font-display text-xl font-bold tracking-tight sm:text-2xl">Who paid</h2>
            <span class="eyebrow">{{ plural(month.cards.length, 'card') }}</span>
        </header>
        <ul class="@container">
            <!-- A card is 63cqw tall. The next one covers all of it but its top edge. -->
            <li v-for="(c, i) in month.cards" :key="c.id" class="relative" :class="{ '-mt-[calc(63.05cqw-4.6rem)]': i }">
                <Link
                    :href="monthPath(month.ref, 'card', c.id)"
                    prefetch
                    view-transition
                    class="block rounded-[1.4rem] transition-transform duration-300 ease-(--ease-out) outline-none hover:-translate-y-2 focus-visible:-translate-y-2 focus-visible:ring-3 focus-visible:ring-ring/60"
                    :style="{ viewTransitionName: sharedName('card', c.id) }"
                >
                    <PayCard :id="c.id" :name="c.name" :line="c.line" :amount="c.amount || '–'" :tag="c.missing ? 'Missing' : c.differs ? 'Check' : null" />
                </Link>
            </li>
        </ul>
    </section>
</template>
