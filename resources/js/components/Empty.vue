<script setup lang="ts">
// Nothing to show. The eyes look anyway.
import Eyes from '@/components/Eyes.vue';

defineProps<{ title?: string; text: string; heading?: boolean }>();
</script>

<template>
    <div class="mx-auto flex max-w-sm animate-rise flex-col items-center gap-4 py-16 text-center">
        <Eyes class="text-6xl" />
        <component :is="heading ? 'h1' : 'p'" v-if="title" tabindex="-1" class="font-display text-3xl font-extrabold tracking-tight outline-none">{{ title }}</component>
        <p class="text-base text-balance text-muted-foreground">{{ text }}</p>
        <slot />
    </div>
</template>
