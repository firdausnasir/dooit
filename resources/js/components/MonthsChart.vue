<script setup lang="ts">
// The last twelve months side by side. A solid bar is a complete month, a striped one is
// not. The month on the big card wears the highlighter, and the line above names the
// month under the pointer, or in focus.
import { Link } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import Tile from '@/components/Tile.vue';
import { monthPath } from '@/lib/text';
import type { MonthRow } from '@/types';

const props = defineProps<{ months: MonthRow[]; total: string; average: string; current?: string }>();

const bars = computed(() => props.months.slice(0, 12).reverse()); // the oldest first
const tallest = computed(() => Math.max(1, ...bars.value.map((m) => m.share)));
const at = ref<MonthRow | null>(null);
const incomplete = computed(() => bars.value.some((m) => m.status !== 'full'));
</script>

<template>
    <Tile :title="at ? at.name : `Last ${bars.length} months`" @mouseleave="at = null">
        <template #aside>
            <span class="eyebrow">{{ at ? at.label : average ? `Avg ${average}` : '' }}</span>
        </template>
        <p class="font-display text-4xl font-extrabold tracking-tight tabular-nums">{{ at ? at.total : total }}</p>
        <ol class="mt-5 flex h-40 items-stretch gap-1 border-b border-dashed sm:gap-1.5">
            <li v-for="(m, i) in bars" :key="m.ref" class="flex-1">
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
                        class="mx-auto block w-full max-w-9 origin-bottom animate-grow rounded-t-md transition-opacity duration-200 group-focus-visible:ring-3 group-focus-visible:ring-ring/50"
                        :class="[
                            m.ref === (at?.ref ?? current)
                                ? 'bg-neon ring-1 ring-neon-edge ring-inset'
                                : m.status === 'full'
                                  ? 'bg-primary'
                                  : 'hatched text-primary ring-1 ring-primary/50 ring-inset',
                            at && at !== m ? 'opacity-40' : '',
                        ]"
                        :style="{ height: `${Math.max(3, (m.share / tallest) * 100)}%`, animationDelay: `${i * 35}ms` }"
                    />
                </Link>
            </li>
        </ol>
        <ol class="mt-2 flex gap-1 text-center sm:gap-1.5" aria-hidden="true">
            <li v-for="m in bars" :key="m.ref" class="eyebrow flex-1 tracking-normal" :class="{ 'font-bold text-foreground': m.ref === (at?.ref ?? current) }">
                {{ bars.length > 8 ? m.short.slice(0, 1) : m.short.slice(0, 3) }}
            </li>
        </ol>
        <p v-if="incomplete" class="mt-3 flex items-center gap-2 text-xs text-muted-foreground">
            <span class="hatched size-3 rounded-xs text-primary ring-1 ring-primary/50 ring-inset" aria-hidden="true" />Not complete yet
        </p>
    </Tile>
</template>
