<script setup lang="ts">
// The body of every page that is not a month. It is as wide as the menu and as a month,
// so no page is narrower than another. On a desktop what the page is about stands on the
// left and stays there, and its list runs down the right, so a row is never a whole
// screen long. On a phone the two are one column.
</script>

<template>
    <div class="grid gap-6 lg:grid-cols-12 lg:items-start lg:gap-8">
        <div class="min-w-0 space-y-6 lg:sticky lg:top-28 lg:col-span-5"><slot name="aside" /></div>
        <div class="min-w-0 space-y-6 lg:col-span-7"><slot /></div>
    </div>
</template>
