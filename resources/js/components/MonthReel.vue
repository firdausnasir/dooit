<script setup lang="ts">
// Every month as a bar, the oldest on the left. It is a chart and the way from one month
// to another in one: a bar opens its month. The bar of the month on the stage is lit in
// the colour of that month, a striped bar is a month that is not complete, and the line
// above names the bar under the pointer. Under the bars are the two numbers that the
// pattern adds up to: the year of the month, and an average month.
import { Link } from '@inertiajs/vue3';
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { monthPath, plural, STAY } from '@/lib/text';
import type { MonthRow, Usual, Year } from '@/types';

const props = defineProps<{ months: MonthRow[]; current: string; year: Year | null; usual: Usual | null }>();

const bars = computed(() => [...props.months].reverse());
const tallest = computed(() => Math.max(1, ...bars.value.map((m) => m.share)));
const at = ref<MonthRow | null>(null);
const running = computed(() => props.year?.year === props.months[0]?.year);

// The strip holds twelve bars. With more months it scrolls, and keeps this one in view.
const strip = ref<HTMLElement>();
function center(smooth: boolean) {
    const bar = strip.value?.querySelector<HTMLElement>('[aria-current]')?.parentElement;
    if (!strip.value || !bar) return;
    strip.value.scrollTo({ left: bar.offsetLeft - (strip.value.clientWidth - bar.offsetWidth) / 2, behavior: smooth ? 'smooth' : 'instant' });
}
onMounted(() => center(false));
watch(
    () => props.current,
    () => void nextTick(() => center(true)),
);
</script>

<template>
    <nav class="flex min-w-0 flex-col" aria-label="Months" @mouseleave="at = null">
        <div class="flex h-5 items-baseline justify-between gap-3 whitespace-nowrap">
            <p class="eyebrow truncate text-ink-muted">{{ at ? at.name : 'Month by month' }}</p>
            <p class="amount truncate text-[13px] text-ink-muted">{{ at ? `${at.total} · ${at.label}` : plural(months.length, 'month') }}</p>
        </div>
        <ol ref="strip" class="no-bar relative mt-3 flex h-28 shrink-0 snap-x items-stretch overflow-x-auto lg:h-auto lg:min-h-52 lg:flex-1">
            <li
                v-for="(m, i) in bars"
                :key="m.ref"
                class="min-w-5 flex-[1_0_calc(100%/12)] snap-center"
                :class="{ 'border-l border-dashed border-ink-line': i && m.short === 'January' }"
            >
                <Link
                    :href="monthPath(m.ref)"
                    prefetch
                    v-bind="STAY"
                    :aria-current="m.ref === current ? 'page' : undefined"
                    :aria-label="`${m.name}, ${m.total}, ${m.label}`"
                    class="group flex h-full flex-col gap-2 px-[3px] outline-none sm:px-1"
                    @mouseenter="at = m"
                    @focus="at = m"
                    @blur="at = null"
                >
                    <span class="flex flex-1 items-end">
                        <span
                            class="block w-full origin-bottom animate-grow rounded-md transition-[height,background-color,opacity] duration-500 ease-(--ease-out) group-hover:opacity-100 group-focus-visible:ring-3 group-focus-visible:ring-neon/60"
                            :class="
                                m.ref === current
                                    ? 'bg-mood shadow-[0_0_24px_-4px_var(--mood)]'
                                    : m.status === 'full'
                                      ? 'bg-ink-foreground opacity-25 group-hover:opacity-70'
                                      : 'hatched text-ink-foreground opacity-45 ring-1 ring-ink-foreground/40 ring-inset'
                            "
                            :style="{ height: `${Math.max(4, (m.share / tallest) * 100)}%`, animationDelay: `${Math.min(i, 14) * 30}ms` }"
                        />
                    </span>
                    <span class="eyebrow text-center tracking-normal" :class="m.ref === current ? 'font-bold text-ink-foreground' : 'text-ink-muted'" aria-hidden="true">{{
                        m.short.slice(0, 1)
                    }}</span>
                </Link>
            </li>
        </ol>
        <dl class="mt-4 grid grid-cols-2 gap-x-4 border-t border-ink-line pt-4">
            <div class="min-w-0">
                <dt class="eyebrow truncate text-ink-muted">{{ year ? `${year.year} ${running ? 'so far' : 'in all'}` : 'This year' }}</dt>
                <dd class="amount mt-1 truncate text-[17px] text-ink-foreground">{{ year?.total ?? '–' }}</dd>
            </div>
            <div class="min-w-0" :title="usual?.average ? `The average of ${plural(usual.full, 'complete month')}` : 'After the first complete month'">
                <dt class="eyebrow truncate text-ink-muted">Average month</dt>
                <dd class="amount mt-1 truncate text-[17px] text-ink-foreground">{{ usual?.average || '–' }}</dd>
            </div>
        </dl>
    </nav>
</template>
