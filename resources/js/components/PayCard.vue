<script setup lang="ts">
// A card as the plastic it is, with its name and the amount along the top edge. Every
// card is the same ink: its name and its last digits tell it apart, not a colour.
import { Landmark } from '@lucide/vue';

defineProps<{ name: string; line: string; amount?: string; tag?: string | null; account?: boolean; resting?: boolean }>();
</script>

<template>
    <span class="plastic sheen flex aspect-[1.586] w-full flex-col justify-between rounded-[1.4rem] p-4 text-left sm:p-5" :class="{ 'opacity-60': resting }">
        <span class="flex items-start justify-between gap-3">
            <span class="min-w-0">
                <span class="block truncate font-display text-lg leading-tight font-bold tracking-tight">{{ name }}</span>
                <span class="mt-0.5 block truncate font-mono text-[11px] tracking-[0.08em] uppercase opacity-75">{{ line }}</span>
            </span>
            <span class="flex shrink-0 flex-col items-end gap-1">
                <span v-if="amount" class="amount text-[17px] font-semibold">{{ amount }}</span>
                <span v-if="tag" class="flag">{{ tag }}</span>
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
