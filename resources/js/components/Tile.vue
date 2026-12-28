<script setup lang="ts">
// One box of the grid. Its title is small print, the way a statement labels a column.
defineProps<{ title?: string; aside?: string }>();
</script>

<template>
    <section class="@container rounded-3xl bg-card p-5 shadow-xs ring-1 ring-border/70">
        <header v-if="title || $slots.aside" class="mb-3 flex items-baseline justify-between gap-3">
            <h2 class="eyebrow">{{ title }}</h2>
            <slot name="aside"><span v-if="aside" class="amount text-muted-foreground">{{ aside }}</span></slot>
        </header>
        <slot />
    </section>
</template>
