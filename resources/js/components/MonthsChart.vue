<script setup lang="ts">
// The last twelve months side by side. A solid bar is a complete month, a hollow one is
// not. The line above names the month under the pointer, or in focus.
import { Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import { monthPath } from '@/lib/text';
import type { MonthRow } from '@/types';

const props = defineProps<{ months: MonthRow[]; total: string; average: string }>();

const bars = computed(() => props.months.slice(0, 12).reverse()); // the oldest first
const tallest = computed(() => Math.max(1, ...bars.value.map((m) => m.share)));
const at = ref<MonthRow | null>(null);
const incomplete = computed(() => bars.value.some((m) => m.status !== 'full'));
</script>

<template>
    <section class="rounded-2xl bg-card p-4 shadow-xs" aria-labelledby="chart-title" @mouseleave="at = null">
        <div class="mb-4 flex items-end justify-between gap-4">
            <div>
                <h2 id="chart-title" class="text-sm font-semibold text-muted-foreground">{{ at ? at.name : `Last ${bars.length} months` }}</h2>
                <p class="mt-1 text-2xl font-bold tracking-tight tabular-nums">{{ at ? at.total : total }}</p>
            </div>
            <p class="text-right text-sm text-muted-foreground tabular-nums">
                <template v-if="at">{{ at.label }}</template>
                <template v-else-if="average">Average {{ average }}<br />a month</template>
            </p>
        </div>
        <ol class="flex h-36 items-stretch gap-1 border-b sm:gap-1.5">
            <li v-for="m in bars" :key="m.ref" class="flex-1">
                <Link
                    :href="monthPath(m.ref)"
                    prefetch
                    class="group flex h-full flex-col justify-end outline-none"
                    :aria-label="`${m.name}, ${m.total}, ${m.label}`"
                    @mouseenter="at = m"
                    @focus="at = m"
                    @blur="at = null"
                >
                    <span
                        class="mx-auto block w-full max-w-8 rounded-t-sm transition-opacity group-focus-visible:ring-3 group-focus-visible:ring-ring/50"
                        :class="[m.status === 'full' ? 'bg-primary' : 'border-2 border-b-0 border-primary bg-primary/10', at && at !== m ? 'opacity-45' : '']"
                        :style="{ height: `${Math.max(2, (m.share / tallest) * 100)}%` }"
                    />
                </Link>
            </li>
        </ol>
        <ol class="mt-1.5 flex gap-1 text-center text-[11px] text-muted-foreground sm:gap-1.5" aria-hidden="true">
            <li v-for="m in bars" :key="m.ref" class="flex-1">{{ bars.length > 8 ? m.short.slice(0, 1) : m.short.slice(0, 3) }}</li>
        </ol>
        <p v-if="incomplete" class="mt-3 flex items-center gap-2 text-xs text-muted-foreground">
            <span class="size-3 rounded-xs border-2 border-primary bg-primary/10" aria-hidden="true" />Not complete
        </p>
    </section>
</template>
