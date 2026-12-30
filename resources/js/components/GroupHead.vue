<script setup lang="ts">
// The heading of a group of bills: what the group is, how many are in it, and a few words
// or a button at the right end. It is as loud as its bills, see Look in lib/bills.ts.
import type { Look } from '@/lib/bills';

defineProps<{ title: string; count: number; look: Look; note?: string; small?: string }>();

const TITLES: Record<Look, string> = {
    overdue: 'text-xl font-bold',
    now: 'text-xl font-bold',
    later: 'text-[17px] font-semibold',
    done: 'text-[17px] font-semibold text-muted-foreground',
};
const COUNTS: Record<Look, string> = {
    overdue: 'bg-more text-ink',
    now: 'bg-primary text-primary-foreground',
    later: 'bg-secondary text-secondary-foreground',
    done: 'bg-muted text-muted-foreground',
};
</script>

<template>
    <div class="mb-2.5 flex min-h-8 items-center justify-between gap-3 px-4">
        <div class="shrink-0">
            <h2 class="flex items-center gap-2.5 leading-tight" :class="TITLES[look]">
                {{ title }}
                <span class="grid h-6 min-w-6 place-items-center rounded-full px-1.5 text-[13px] font-bold tabular-nums" :class="COUNTS[look]">{{ count }}</span>
            </h2>
            <p v-if="small" class="mt-0.5 text-[13px] text-muted-foreground">{{ small }}</p>
        </div>
        <slot>
            <p v-if="note" class="text-right text-[13px] leading-snug text-muted-foreground">{{ note }}</p>
        </slot>
    </div>
</template>
