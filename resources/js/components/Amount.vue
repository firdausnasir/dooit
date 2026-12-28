<script setup lang="ts">
defineProps<{ value: string }>();
</script>

<template>
    <p class="flex items-baseline gap-2 leading-none font-bold tracking-tight tabular-nums">
        <span class="text-lg font-semibold text-muted-foreground">RM</span>
        <span :class="value.length > 9 ? 'text-4xl' : 'text-5xl'">{{ value }}</span>
    </p>
</template>
