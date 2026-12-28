<script setup lang="ts">
// Every month as a bar, the oldest on the left. It is a chart and the way from one month
// to another in one: a bar opens its month. The bar of the month on the stage is lit in
// the colour of that month, a striped bar is a month that is not complete, and the line
// above names the bar under the pointer.
import { Link } from '@inertiajs/vue3';
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import { monthPath } from '@/lib/text';
import type { MonthRow } from '@/types';

const props = defineProps<{ months: MonthRow[]; current: string; stay?: boolean }>();

const bars = computed(() => [...props.months].reverse());
const tallest = computed(() => Math.max(1, ...bars.value.map((m) => m.share)));
const at = ref<MonthRow | null>(null);
const here = computed(() => at.value ?? props.months.find((m) => m.ref === props.current));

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
        <div class="flex items-baseline justify-between gap-3">
            <p class="eyebrow text-ink-muted">{{ at ? at.name : 'Month by month' }}</p>
            <p v-if="here" class="amount text-[13px] text-ink-muted">{{ at ? `${here.total} · ${here.label}` : `${months.length} so far` }}</p>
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
                    :replace="stay"
                    :preserve-state="stay"
                    :preserve-scroll="stay"
                    :view-transition="!stay"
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
    </nav>
</template>
