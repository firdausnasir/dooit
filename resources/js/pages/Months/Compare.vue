<script setup lang="ts">
// One month next to the month before it. The difference is the headline, and the light
// of the stage says which way it went.
import { ArrowDownRight, ArrowUpRight, Equal } from '@lucide/vue';
import { computed } from 'vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { monthPath } from '@/lib/text';
import type { Compare, Month } from '@/types';

const props = defineProps<{ month: Month & { compare: Compare } }>();

const way = (diff: string) => (diff.endsWith('less') ? 'less' : diff.endsWith('more') ? 'more' : 'calm');
const mood = computed(() => way(props.month.compare.diff));
const ICONS = { less: ArrowDownRight, more: ArrowUpRight, calm: Equal };
</script>

<template>
    <PageHeader title="Compared" :small="month.name" :back="monthPath(month.ref)" />
    <Split>
        <template #aside>
            <article
                class="stage animate-rise rounded-[2rem]"
                :data-mood="mood"
                :aria-label="`${month.name} next to ${month.compare.with}`"
                :style="{ viewTransitionName: 'stage' }"
            >
                <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
                <div class="p-5 sm:p-8">
                    <p class="eyebrow text-ink-muted">{{ month.short }} next to {{ month.compare.with }}{{ month.compare.whole ? '' : ', same days' }}</p>
                    <h2 class="mt-8 flex items-center gap-3 text-[clamp(2.25rem,11vw,4rem)] leading-none font-extrabold text-mood">
                        <span class="grid size-[1.05em] shrink-0 place-items-center rounded-full bg-mood text-ink"
                            ><component :is="ICONS[mood]" class="size-[0.6em]" stroke-width="2.5" aria-hidden="true"
                        /></span>
                        <span class="min-w-0 text-balance">{{ mood === 'calm' ? 'The same' : month.compare.diff }}</span>
                    </h2>
                    <dl class="mt-8 grid grid-cols-2 gap-3">
                        <div class="frost rounded-2xl px-4 py-3.5">
                            <dt class="eyebrow text-ink-muted">{{ month.name }}</dt>
                            <dd class="mt-1.5 text-2xl font-bold tabular-nums sm:text-3xl">{{ month.compare.now }}</dd>
                        </div>
                        <div class="frost rounded-2xl px-4 py-3.5">
                            <dt class="eyebrow text-ink-muted">{{ month.compare.with }}</dt>
                            <dd class="mt-1.5 text-2xl font-bold text-ink-muted tabular-nums sm:text-3xl">{{ month.compare.was }}</dd>
                        </div>
                    </dl>
                </div>
            </article>
        </template>
        <Rows title="By card">
            <Row
                v-for="c in month.compare.cards"
                :key="c.id"
                :icon="c.diff ? ICONS[way(c.diff)] : Equal"
                :title="c.name"
                :small="`${c.line}. ${c.text}`"
                :value="c.diff || 'Left out'"
            />
        </Rows>
    </Split>
</template>
