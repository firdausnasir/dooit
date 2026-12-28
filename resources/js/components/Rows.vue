<script setup lang="ts">
defineProps<{ title?: string }>();
</script>

<template>
    <section>
        <h2 v-if="title || $slots.title" class="eyebrow mb-2.5 flex items-baseline gap-2 px-4"><slot name="title">{{ title }}</slot></h2>
        <ul class="panel overflow-hidden [&>li+li]:border-t [&>li+li]:border-border/70">
            <slot />
        </ul>
    </section>
</template>
