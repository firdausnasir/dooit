<script setup lang="ts">
// The name with its two o's as a pair of eyes: Dooit keeps an eye on your duit.
import { Link } from '@inertiajs/vue3';

defineProps<{ plain?: boolean }>();
</script>

<template>
    <component
        :is="plain ? 'span' : Link"
        :href="plain ? undefined : '/'"
        class="group inline-flex items-baseline rounded-md font-display text-[26px] leading-none font-extrabold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        :aria-label="plain ? 'dooit' : 'dooit, go to Home'"
        :role="plain ? 'img' : undefined"
    >
        <span aria-hidden="true">d</span>
        <span aria-hidden="true" class="mx-[0.05em] inline-flex gap-[0.07em]">
            <span v-for="eye in 2" :key="eye" class="grid size-[0.6em] place-items-center rounded-full bg-neon ring-1 ring-neon-edge ring-inset">
                <span
                    class="size-[0.24em] translate-x-[0.07em] translate-y-[0.06em] rounded-full bg-neon-foreground transition-transform duration-300 ease-(--ease-out) group-hover:-translate-x-[0.07em] group-hover:-translate-y-[0.04em]"
                />
            </span>
        </span>
        <span aria-hidden="true">it</span>
    </component>
</template>
