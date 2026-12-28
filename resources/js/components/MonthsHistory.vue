<script setup lang="ts">
// Every month, year by year, as a row of glasses: each one is filled as far as its month
// reached next to the most expensive one. The month on the stage is lime, and a striped
// one is not complete.
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import { monthPath } from '@/lib/text';
import type { MonthRow } from '@/types';

const props = defineProps<{ months: MonthRow[]; years: { year: string; total: string }[]; current?: string }>();
const byYear = computed(() => props.years.map((y) => ({ ...y, months: props.months.filter((m) => m.year === y.year).reverse() })));
</script>

<template>
    <section class="panel p-4 sm:p-6">
        <header class="mb-1 flex items-baseline justify-between gap-3 px-1">
            <h2 class="font-display text-xl font-bold tracking-tight sm:text-2xl">Every month</h2>
            <span class="eyebrow">{{ months.length }} so far</span>
        </header>
        <div v-for="y in byYear" :key="y.year" class="mt-5">
            <h3 class="mb-2 flex items-baseline justify-between gap-3 px-1">
                <span class="voice text-2xl leading-none">{{ y.year }}</span>
                <span class="amount text-muted-foreground">{{ y.total }}</span>
            </h3>
            <ol class="grid grid-cols-3 gap-1.5 sm:grid-cols-4 md:grid-cols-6 lg:gap-2 xl:grid-cols-12">
                <li v-for="(m, i) in y.months" :key="m.ref">
                    <Link
                        :href="monthPath(m.ref)"
                        prefetch
                        view-transition
                        :aria-label="`${m.name}, ${m.total}, ${m.label}`"
                        class="press group relative isolate flex h-22 flex-col justify-between overflow-hidden rounded-2xl bg-muted p-2.5 outline-none hover:ring-2 hover:ring-foreground/25 focus-visible:ring-3 focus-visible:ring-ring/50 xl:h-32"
                        :class="{ 'ring-2 ring-foreground': m.ref === current }"
                    >
                        <span
                            class="absolute inset-x-0 bottom-0 -z-10 origin-bottom animate-grow"
                            :class="m.ref === current ? 'bg-neon' : m.status === 'full' ? 'bg-foreground/12' : 'hatched text-foreground/20'"
                            :style="{ height: `${Math.max(m.share, 3)}%`, animationDelay: `${i * 30}ms` }"
                            aria-hidden="true"
                        />
                        <span class="flex items-center justify-between gap-1 text-[13px] font-semibold" :class="{ 'text-neon-foreground': m.ref === current && m.share > 80 }">
                            {{ m.short.slice(0, 3) }}
                            <span v-if="m.status !== 'full'" class="size-1.5 rounded-full" :class="m.status === 'missing' ? 'bg-more' : 'bg-quiet'" :title="m.label" />
                        </span>
                        <span class="amount text-[12px] xl:text-[11px]" :class="m.ref === current && m.share > 18 ? 'text-neon-foreground' : ''">{{ m.total }}</span>
                    </Link>
                </li>
            </ol>
        </div>
    </section>
</template>
