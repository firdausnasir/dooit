<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
</script>

<template>
    <Link
        href="/"
        class="inline-flex items-center gap-2 rounded-md text-[22px] font-bold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        aria-label="dooit, go to Home"
    >
        <svg aria-hidden="true" class="size-6 fill-primary in-[.dark-menu]:fill-neon dark:fill-neon" viewBox="0 0 26 26">
            <rect x="1" y="13" width="6" height="11" rx="1.8" />
            <rect x="10" y="8" width="6" height="16" rx="1.8" />
            <rect x="19" y="2" width="6" height="22" rx="1.8" />
        </svg>
        <span>dooit</span>
    </Link>
</template>
