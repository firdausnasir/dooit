<script setup lang="ts">
// What a month is made of: where it went, and which card paid. The strip on top is the
// whole month, cut by group. The largest group gets the highlighter.
import { computed, ref } from 'vue';
import Entry from '@/components/Entry.vue';
import Tile from '@/components/Tile.vue';
import { iconOf } from '@/lib/icons';
import { monthPath, plural } from '@/lib/text';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();
const FIRST = 6;
const all = ref(false);
const categories = computed(() => (all.value || props.month.categories.length <= FIRST + 1 ? props.month.categories : props.month.categories.slice(0, FIRST)));
const to = (...parts: (string | number)[]) => monthPath(props.month.ref, ...parts);

// Shares are sizes next to the largest group, so the strip only needs their proportions.
const strip = computed(() => {
    const sum = props.month.categories.reduce((n, c) => n + c.share, 0) || 1;
    return props.month.categories.filter((c) => c.share > 0).map((c, i) => ({ name: c.name, width: (c.share / sum) * 100, ink: Math.max(0.16, 1 - i * 0.17) }));
});
</script>

<template>
    <Tile v-if="month.categories.length" title="Where it went" :aside="plural(month.categories.length, 'group')">
        <div class="mb-3 flex h-3.5 gap-[3px]" aria-hidden="true">
            <span
                v-for="(s, i) in strip"
                :key="s.name"
                class="h-full min-w-1 origin-left animate-fill rounded-[5px]"
                :class="i ? 'bg-primary' : 'bg-neon ring-1 ring-neon-edge ring-inset'"
                :style="{ width: `${s.width}%`, opacity: i ? s.ink : 1, animationDelay: `${i * 45}ms` }"
            />
        </div>
        <ul class="gap-x-8 @lg:columns-2">
            <Entry v-for="(c, i) in categories" :key="c.name" :to="to('category', c.name)" :icon="iconOf(c.name)" :title="c.name" :value="c.amount" :marked="i === 0" />
            <Entry v-if="categories.length < month.categories.length" :title="`Show all ${month.categories.length}`" class="font-semibold" @press="all = true" />
        </ul>
    </Tile>
    <Tile v-if="month.cards.length" title="Who paid" :aside="plural(month.cards.length, 'card')">
        <ul>
            <Entry
                v-for="c in month.cards"
                :key="c.id"
                :to="to('card', c.id)"
                :title="c.name"
                :small="c.line"
                :tag="c.missing ? 'Missing' : c.differs ? 'Check' : null"
                :value="c.amount || '–'"
            />
        </ul>
    </Tile>
</template>
