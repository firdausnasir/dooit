<script setup lang="ts">
// The due date of a bill at the left end of its row, as a leaf of a calendar, so that a
// list can be read by its dates alone. The row says the date in words for a screen reader,
// and for everyone on a very narrow phone, which has no room for the leaf.
import type { Tile } from '@/types';

defineProps<{ tile: Tile; overdue?: boolean }>();
</script>

<template>
    <span class="grid h-12 w-11 shrink-0 max-[359px]:hidden content-center justify-items-center rounded-xl" :class="overdue ? 'bg-more text-ink' : 'bg-muted'" aria-hidden="true">
        <span class="text-[11px] leading-tight font-semibold" :class="{ 'text-muted-foreground': !overdue }">{{ tile.month }}</span>
        <span class="text-[19px] leading-tight font-bold tabular-nums">{{ tile.day }}</span>
    </span>
</template>
