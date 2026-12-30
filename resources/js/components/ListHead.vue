<script setup lang="ts">
// The heading of a list: its name, how many there are, a few words at the right end, and
// one line under it.
defineProps<{ title: string; count?: number; note?: string }>();
</script>

<template>
    <div class="mb-2.5 px-4">
        <div class="flex min-h-6 items-center gap-2">
            <h2 class="shrink-0 text-[17px] font-bold">{{ title }}</h2>
            <span v-if="count !== undefined" class="text-[15px] font-medium text-muted-foreground tabular-nums">{{ count }}</span>
            <span class="flex-1" />
            <span v-if="note" class="text-right text-[13px] text-muted-foreground">{{ note }}</span>
        </div>
        <p v-if="$slots.default" class="text-[13px] leading-snug text-muted-foreground"><slot /></p>
    </div>
</template>
