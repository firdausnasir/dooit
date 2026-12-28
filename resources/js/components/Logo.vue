<script setup lang="ts">
// The name, with its two o's as the eyes.
import { Link } from '@inertiajs/vue3';
import Eyes from '@/components/Eyes.vue';

defineProps<{ plain?: boolean }>();
</script>

<template>
    <component
        :is="plain ? 'span' : Link"
        :href="plain ? undefined : '/'"
        :view-transition="plain ? undefined : true"
        class="inline-flex items-baseline rounded-md font-display text-[26px] leading-none font-extrabold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
        :aria-label="plain ? 'dooit' : 'dooit, go to Home'"
        :role="plain ? 'img' : undefined"
    >
        <span aria-hidden="true">d</span>
        <Eyes class="mx-[0.05em] translate-y-[0.04em] text-[0.6em]" />
        <span aria-hidden="true">it</span>
    </component>
</template>
