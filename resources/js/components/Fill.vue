<script setup lang="ts">
// How much of a goal is there. The amounts next to it say the same, so a screen reader
// skips it. thick is the one on the pool itself.
defineProps<{ value: number; thick?: boolean }>();
</script>

<template>
    <span class="block overflow-hidden rounded-full bg-muted" :class="thick ? 'h-2.5' : 'h-1.5'" aria-hidden="true">
        <span
            class="block h-full rounded-full bg-foreground transition-transform duration-600 ease-(--ease-out)"
            :style="{ transform: `translateX(${Math.max(1.5, value) - 100}%)` }"
        />
    </span>
</template>
