<script setup lang="ts">
// One month next to the month before it. The difference is the headline, in highlighter
// when the month cost less.
import { computed } from 'vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { monthPath } from '@/lib/text';
import type { Compare, Month } from '@/types';

const props = defineProps<{ month: Month & { compare: Compare } }>();

const same = computed(() => props.month.compare.diff === 'Same');
const less = computed(() => props.month.compare.diff.endsWith('less'));
</script>

<template>
    <PageHeader title="Compared" :small="month.name" :back="monthPath(month.ref)" />
    <div class="mx-auto max-w-2xl space-y-6">
        <article class="ink-sheet torn animate-rise rounded-t-[1.75rem] pb-2" :aria-label="`${month.name} next to ${month.compare.with}`">
            <div class="px-5 pt-5 pb-7 sm:px-8 sm:pt-7 sm:pb-8">
                <p class="eyebrow text-ink-muted">{{ month.short }} next to {{ month.compare.with }}{{ month.compare.whole ? '' : ', same days' }}</p>
                <h2 class="mt-6 font-display text-4xl font-semibold tracking-tight sm:text-5xl">
                    <span v-if="same || less" class="highlight headline animate-swipe">{{ same ? 'The same' : month.compare.diff }}</span>
                    <span v-else class="text-more">{{ month.compare.diff }}</span>
                </h2>
                <dl class="mt-7 grid grid-cols-2 gap-3">
                    <div class="rounded-2xl bg-ink-raised px-4 py-3">
                        <dt class="eyebrow text-ink-muted">{{ month.name }}</dt>
                        <dd class="amount mt-1 text-lg">{{ month.compare.now }}</dd>
                    </div>
                    <div class="rounded-2xl bg-ink-raised px-4 py-3">
                        <dt class="eyebrow text-ink-muted">{{ month.compare.with }}</dt>
                        <dd class="amount mt-1 text-lg text-ink-muted">{{ month.compare.was }}</dd>
                    </div>
                </dl>
            </div>
        </article>
        <Rows title="By card">
            <Row v-for="c in month.compare.cards" :key="c.id" :title="c.name" :small="`${c.line}. ${c.text}`" :value="c.diff || 'Left out'" />
        </Rows>
    </div>
</template>
