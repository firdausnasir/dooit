<script setup lang="ts">
// A card the way it lies in a wallet: plastic, with the name and the amount along its top
// edge, so that a stack of them still reads. Its colour follows its number, so a card
// looks the same on every screen.
import { Landmark } from '@lucide/vue';

defineProps<{ id: number; name: string; line: string; amount?: string; tag?: string | null; account?: boolean; resting?: boolean }>();
</script>

<template>
    <span
        class="plastic sheen flex aspect-[1.586] w-full flex-col justify-between rounded-[1.4rem] p-4 text-left sm:p-5"
        :class="{ 'opacity-60 saturate-0': resting }"
        :data-skin="id % 6"
    >
        <span class="flex items-start justify-between gap-3">
            <span class="min-w-0">
                <span class="block truncate font-display text-lg leading-tight font-bold tracking-tight">{{ name }}</span>
                <span class="mt-0.5 block truncate font-mono text-[11px] tracking-[0.08em] uppercase opacity-75">{{ line }}</span>
            </span>
            <span class="flex shrink-0 flex-col items-end gap-1">
                <span v-if="amount" class="amount text-[17px] font-semibold">{{ amount }}</span>
                <span v-if="tag" class="rounded-full bg-black/80 px-2 py-0.5 font-mono text-[10px] font-semibold tracking-[0.08em] text-white uppercase">{{ tag }}</span>
            </span>
        </span>
        <span class="flex items-end justify-between" aria-hidden="true">
            <Landmark v-if="account" class="size-8 opacity-80" stroke-width="1.5" />
            <!-- The chip. -->
            <span v-else class="grid h-8 w-11 grid-cols-3 overflow-hidden rounded-md bg-white/35 ring-1 ring-white/40 ring-inset">
                <span class="border-r border-black/15" /><span class="border-y border-black/15" /><span class="border-l border-black/15" />
            </span>
            <span class="flex gap-1 opacity-70">
                <i v-for="dot in 4" :key="dot" class="size-1.5 rounded-full bg-current" />
            </span>
        </span>
    </span>
</template>
