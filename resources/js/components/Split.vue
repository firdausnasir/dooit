<script setup lang="ts">
// The body of nearly every page. It is as wide as the menu, so no page is narrower than
// another. On a desktop what the page is about stands on the left, and its list runs down
// the right, so a row is never a whole screen long. stay keeps the left in view: only for
// a left side that is lower than the window. On a phone the two are one column.
defineProps<{ stay?: boolean }>();
</script>

<template>
    <div class="grid gap-7 lg:grid-cols-12 lg:items-start lg:gap-8">
        <div class="min-w-0 space-y-6 lg:col-span-5" :class="{ 'lg:sticky lg:top-28': stay }"><slot name="aside" /></div>
        <div class="min-w-0 space-y-7 lg:col-span-7"><slot /></div>
    </div>
</template>
