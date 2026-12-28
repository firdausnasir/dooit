<script setup lang="ts">
// Where the month went, as a mosaic: one tile for each group, as large as its part of the
// month. The larger the group, the more ink its tile has, so the eye starts at the group
// that cost most. A tile opens its transactions. The list beside it says the same in
// words, because a small tile has no room for its name.
import { Link } from '@inertiajs/vue3';
import { useElementSize } from '@vueuse/core';
import { computed, ref } from 'vue';
import Entry from '@/components/Entry.vue';
import { iconOf } from '@/lib/icons';
import { monthPath, plural, sharedName } from '@/lib/text';
import { treemap } from '@/lib/treemap';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();
const to = (name: string) => monthPath(props.month.ref, 'category', name);

const FIRST = 6;
const all = ref(false);
const listed = computed(() => (all.value || props.month.categories.length <= FIRST + 1 ? props.month.categories : props.month.categories.slice(0, FIRST)));

// A share is the size of a group next to the largest one. The smallest still gets a
// tile that can be seen and pressed.
const board = ref<HTMLElement>();
const { width, height } = useElementSize(board);
const GAP = 4;
// How much ink a tile has, by its place. The two largest are dark with light text. No
// tile is in between, where neither colour of text reads well.
const TONES = [92, 72, 30, 24, 19, 15, 12, 10];
const tiles = computed(() => {
    if (!width.value || !height.value) return []; // not measured yet, and a tile must not start at no size
    const groups = props.month.categories;
    const boxes = treemap(
        groups.map((c) => Math.max(c.share, 5)),
        width.value + GAP,
        height.value + GAP,
    );
    return boxes.map((box, i) => {
        const [w, h] = [box.w - GAP, box.h - GAP];
        return {
            ...groups[i],
            tone: TONES[i] ?? 8,
            icon: iconOf(groups[i].name),
            w,
            h,
            x: box.x,
            y: box.y,
            size: w >= 128 && h >= 104 ? 'large' : w >= 84 && h >= 60 ? 'medium' : w >= 30 && h >= 30 ? 'small' : 'none',
        };
    });
});
</script>

<template>
    <!-- The box stays on a month that cost nothing, so the one beside it keeps its place. -->
    <section class="panel @container flex flex-col p-4 sm:p-6">
        <header class="mb-4 flex items-baseline justify-between gap-3 px-1">
            <h2 class="font-display text-xl font-bold tracking-tight sm:text-2xl">Where it went</h2>
            <span v-if="month.categories.length" class="eyebrow">{{ plural(month.categories.length, 'group') }}</span>
        </header>
        <p v-if="!month.categories.length" class="grid flex-1 place-items-center px-1 py-10 text-center text-muted-foreground">Nothing was spent in {{ month.name }}.</p>
        <div v-else class="grid flex-1 gap-5 @2xl:grid-cols-[minmax(0,1fr)_17.5rem] @2xl:gap-7">
            <div ref="board" class="relative h-88 @2xl:h-auto @2xl:min-h-104" aria-hidden="true">
                <Link
                    v-for="(t, i) in tiles"
                    :key="t.name"
                    :href="to(t.name)"
                    prefetch
                    view-transition
                    tabindex="-1"
                    :data-deep="t.tone > 50 ? '' : undefined"
                    :title="`${t.name}, ${t.amount}`"
                    class="tile absolute animate-pop overflow-hidden transition-[left,top,width,height,background-color,color,opacity] duration-700 ease-(--ease-out) outline-none hover:opacity-85 active:opacity-75"
                    :class="t.size === 'large' ? 'rounded-3xl' : t.size === 'medium' ? 'rounded-2xl' : 'rounded-xl'"
                    :style="{
                        left: `${t.x}px`,
                        top: `${t.y}px`,
                        width: `${t.w}px`,
                        height: `${t.h}px`,
                        animationDelay: `${i * 40}ms`,
                        '--tone': t.tone,
                        viewTransitionName: sharedName('group', t.name),
                    }"
                >
                    <span v-if="t.size === 'large'" class="flex h-full flex-col justify-between p-4">
                        <span class="grid size-9 place-items-center rounded-xl bg-current/10"><component :is="t.icon" class="size-5" /></span>
                        <span>
                            <span class="block text-sm leading-tight font-semibold text-balance">{{ t.name }}</span>
                            <span
                                class="mt-0.5 block font-display leading-none font-extrabold tracking-tight tabular-nums [font-stretch:88%]"
                                :class="i ? 'text-2xl' : 'text-[clamp(1.75rem,9cqw,2.75rem)]'"
                                >{{ t.amount }}</span
                            >
                        </span>
                    </span>
                    <span v-else-if="t.size === 'medium'" class="flex h-full flex-col justify-between p-2.5">
                        <component :is="t.icon" class="size-4.5" />
                        <span>
                            <span class="block truncate text-xs font-semibold">{{ t.name }}</span>
                            <span class="block font-mono text-[13px] font-semibold tracking-tight tabular-nums">{{ t.amount }}</span>
                        </span>
                    </span>
                    <span v-else-if="t.size === 'small'" class="grid h-full place-items-center"><component :is="t.icon" class="size-4" /></span>
                </Link>
            </div>
            <!-- As tall as its longest, so that a month with fewer groups moves nothing below it. -->
            <ul class="min-h-77 @2xl:min-h-0">
                <Entry v-for="c in listed" :key="c.name" :to="to(c.name)" :icon="iconOf(c.name)" :title="c.name" :value="c.amount" />
                <Entry v-if="listed.length < month.categories.length" :title="`Show all ${month.categories.length}`" class="font-semibold" @press="all = true" />
            </ul>
        </div>
    </section>
</template>
