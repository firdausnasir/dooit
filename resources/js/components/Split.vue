<script setup lang="ts">
// The body of nearly every page. It is as wide as the menu, so no page is narrower than
// another. On a desktop the list runs down the left, and what the page is about, or what
// he opened, stands at the right of it. stay keeps the right in view: only for a side that
// is lower than the window. On a phone the two are one column, and the side comes first.
import { wide } from '@/lib/wide';

defineProps<{ stay?: boolean }>();
</script>

<template>
    <div class="grid gap-7 lg:grid-cols-12 lg:items-start lg:gap-8">
        <div v-if="!wide" class="min-w-0 space-y-6"><slot name="aside" /></div>
        <div class="min-w-0 space-y-7 lg:col-span-7"><slot /></div>
        <div v-if="wide" class="col-span-5 min-w-0 space-y-6" :class="{ 'sticky top-28': stay }"><slot name="aside" /></div>
    </div>
</template>
