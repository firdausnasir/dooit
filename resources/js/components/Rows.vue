<script setup lang="ts">
defineProps<{ title?: string }>();
</script>

<template>
    <section>
        <h2 v-if="title || $slots.title" class="eyebrow mb-2 flex items-baseline gap-2 px-4"><slot name="title">{{ title }}</slot></h2>
        <ul class="overflow-hidden rounded-3xl bg-card shadow-xs ring-1 ring-border/70 [&>li+li]:border-t [&>li+li]:border-dashed">
            <slot />
        </ul>
    </section>
</template>
