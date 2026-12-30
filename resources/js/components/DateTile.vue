<script setup lang="ts">
// What stands at the left end of a bill, so that a list can be read down that edge alone:
// the due date as a leaf of a calendar, or a check when it is paid. The leaf is as loud as
// the bill: pink, then full ink, then grey. The row says the date in words for a screen
// reader, and for everyone on a very narrow phone, which has no room for the leaf.
import { Check } from '@lucide/vue';
import type { Look } from '@/lib/bills';
import type { Tile } from '@/types';

defineProps<{ tile: Tile | null; look: Look }>();

const LOOKS: Record<Look, string> = {
    overdue: 'bg-more text-ink',
    now: 'bg-primary text-primary-foreground',
    later: 'bg-muted text-muted-foreground',
    done: 'text-muted-foreground',
};
</script>

<template>
    <span class="grid w-11 shrink-0 content-center justify-items-center rounded-xl max-[359px]:hidden" :class="[LOOKS[look], tile ? 'h-12' : 'h-8']" aria-hidden="true">
        <template v-if="tile">
            <span class="text-[11px] leading-tight font-semibold">{{ tile.month }}</span>
            <span class="text-[19px] leading-tight font-bold tabular-nums">{{ tile.day }}</span>
        </template>
        <Check v-else class="size-5" stroke-width="2.5" />
    </span>
</template>
