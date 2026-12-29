<script setup lang="ts">
// Add a bill, or Add a pool, at the top right of its list. quiet: something else on the
// screen is the one thing to press.
import { Plus } from '@lucide/vue';
import LinkButton from '@/components/LinkButton.vue';

defineProps<{ to: string; label: string; quiet?: boolean; off?: boolean }>();
</script>

<template>
    <LinkButton :href="to" size="add" :variant="quiet || off ? 'secondary' : 'neon'" :off="off"
        ><Plus class="size-5" stroke-width="2.5" aria-hidden="true" />{{ label }}</LinkButton
    >
</template>
