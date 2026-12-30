<script setup lang="ts">
// The heading of what stands beside the list on a desktop: one bill, one pool, or a form. The
// focus goes here after a link, see app.ts.
import Back from '@/components/Back.vue';

defineProps<{ title: string; back: string; label: string }>();
</script>

<template>
    <div class="flex min-h-11 items-center gap-3">
        <Back :to="back" :label="label" />
        <h2 tabindex="-1" data-title class="min-w-0 flex-1 text-2xl font-extrabold wrap-anywhere outline-none">{{ title }}</h2>
        <slot />
    </div>
</template>
