<script setup lang="ts">
// An amount in a list. MYR stays small, so the digits line up and lead. last is what a
// bill that varies was the last time: a hint, never added up.
defineProps<{ value: string | null; none?: string; last?: string }>();
</script>

<template>
    <span v-if="value" class="amount whitespace-nowrap"><span class="text-[11px] font-semibold text-muted-foreground">MYR</span> {{ value }}</span>
    <span v-else class="block text-right whitespace-nowrap text-muted-foreground">
        <span class="text-[15px]">{{ none ?? 'Varies' }}</span>
        <span v-if="last" class="mt-0.5 block text-[13px] leading-snug tabular-nums">Last {{ last }}</span>
    </span>
</template>
