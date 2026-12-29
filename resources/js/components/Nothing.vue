<script setup lang="ts">
// A list that is empty, or a page that is not there. The eyes wait with him.
import Eyes from '@/components/Eyes.vue';

defineProps<{ title: string; text: string; heading?: boolean }>();
</script>

<template>
    <section class="panel flex flex-col items-center px-6 py-12 text-center">
        <Eyes class="text-[3.25rem]" />
        <component :is="heading ? 'h1' : 'h2'" :tabindex="heading ? -1 : undefined" class="mt-6 text-2xl font-bold outline-none">{{ title }}</component>
        <p class="mt-1.5 text-[15px] text-muted-foreground">{{ text }}</p>
        <div v-if="$slots.default" class="mt-6"><slot /></div>
    </section>
</template>
