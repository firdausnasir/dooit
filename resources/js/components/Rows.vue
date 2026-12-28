<script setup lang="ts">
defineProps<{ title?: string }>();
</script>

<template>
    <section>
        <h2 v-if="title || $slots.title" class="mb-2 flex items-baseline gap-2 px-4 text-sm font-semibold text-muted-foreground"><slot name="title">{{ title }}</slot></h2>
        <ul class="overflow-hidden rounded-2xl bg-card shadow-xs [&>li+li]:border-t">
            <slot />
        </ul>
    </section>
</template>
