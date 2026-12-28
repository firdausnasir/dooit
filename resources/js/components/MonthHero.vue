<script setup lang="ts">
// The one thing Dooit is for: what a month cost, printed like the total of a receipt.
// Under it, in highlighter, how that sits next to the month before.
import { Link } from '@inertiajs/vue3';
import { ArrowDownRight, ArrowRight, ArrowUpRight, FileText, TriangleAlert } from '@lucide/vue';
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import { monthPath } from '@/lib/text';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();
const to = (...parts: string[]) => monthPath(props.month.ref, ...parts);

const full = computed(() => props.month.status === 'full');
const compared = computed(() => {
    const c = props.month.compare;
    if (!c) return null;
    const same = c.diff === 'Same';
    return { same, less: c.diff.endsWith('less'), mark: same ? 'The same' : c.diff, rest: `${same ? 'as' : 'than'} ${c.with}${c.whole ? '' : ', same days'}` };
});
</script>

<template>
    <article class="ink-sheet torn rounded-t-[1.75rem] pb-2" :aria-label="month.name">
        <div class="px-5 pt-5 pb-6 sm:px-8 sm:pt-7 sm:pb-8">
            <div class="flex min-h-8 items-start justify-between gap-3">
                <p class="eyebrow pt-1 text-ink-muted">{{ month.span }}</p>
                <p
                    v-if="full"
                    class="eyebrow -rotate-6 animate-stamp rounded-md border-2 border-dashed border-neon px-2 py-1 font-bold tracking-[0.16em] text-neon"
                    title="Statements cover every day, for every card in use"
                >
                    Complete
                </p>
                <p v-else class="eyebrow rounded-full px-2.5 py-1 font-bold" :class="month.status === 'missing' ? 'bg-more text-ink' : 'bg-ink-raised text-ink-foreground'">
                    {{ month.label }}
                </p>
            </div>

            <h2 class="mt-7 font-display text-2xl font-semibold tracking-tight text-ink-muted sm:text-3xl">
                <span class="text-ink-foreground">{{ month.short }}</span> {{ full ? 'cost you' : 'so far' }}
            </h2>
            <Amount hero class="mt-3" :value="month.total" />

            <p v-if="compared" class="mt-5 text-[17px] leading-relaxed text-ink-muted">
                <Link :href="to('compare')" prefetch class="group rounded-md outline-none focus-visible:ring-3 focus-visible:ring-neon/60">
                    <span v-if="compared.less || compared.same" class="highlight animate-swipe inline-flex items-center gap-1 font-semibold">
                        <ArrowDownRight v-if="compared.less" class="size-4" aria-hidden="true" />{{ compared.mark }}
                    </span>
                    <span v-else class="inline-flex items-center gap-1 font-semibold text-more"><ArrowUpRight class="size-4" aria-hidden="true" />{{ compared.mark }}</span>
                    {{ compared.rest }}
                    <ArrowRight class="ml-0.5 inline size-4 opacity-0 transition-opacity group-hover:opacity-100" aria-hidden="true" />
                </Link>
            </p>

            <Link
                v-if="!full"
                :href="to('statements')"
                prefetch
                class="press mt-5 flex items-center gap-3 rounded-2xl bg-ink-raised px-3.5 py-3 outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
            >
                <span class="grid size-9 shrink-0 place-items-center rounded-xl" :class="month.status === 'missing' ? 'bg-more text-ink' : 'bg-ink text-ink-foreground'">
                    <component :is="month.status === 'missing' ? TriangleAlert : FileText" class="size-4.5" aria-hidden="true" />
                </span>
                <span class="min-w-0 flex-1">
                    <span class="block text-[15px] font-medium">{{ month.title }}</span>
                    <span v-if="month.note" class="block text-[13px] text-ink-muted">{{ month.note }}</span>
                </span>
                <ArrowRight class="size-4 text-ink-muted" aria-hidden="true" />
            </Link>

            <nav class="mt-7 flex flex-wrap gap-2" :aria-label="`More about ${month.name}`">
                <Link
                    :href="to('all')"
                    prefetch
                    class="press inline-flex h-11 items-center gap-2 rounded-full bg-neon px-5 text-[15px] font-semibold text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                >
                    All transactions<ArrowRight class="size-4" aria-hidden="true" />
                </Link>
                <Link
                    v-if="month.compare"
                    :href="to('compare')"
                    prefetch
                    class="press inline-flex h-11 items-center rounded-full bg-ink-raised px-5 text-[15px] font-semibold outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                >
                    Compare
                </Link>
            </nav>
        </div>
    </article>
</template>
