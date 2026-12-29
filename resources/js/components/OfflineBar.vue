<script setup lang="ts">
// Dooit cannot be reached. The page is the copy that this device kept.
import { usePage } from '@inertiajs/vue3';
import { WifiOff } from '@lucide/vue';
import { savedAt } from '@/lib/day';

const page = usePage();
</script>

<template>
    <p v-if="page.props.offline" role="status" class="flex min-h-14 items-center gap-3 rounded-2xl bg-secondary px-4 py-2 text-[15px] leading-snug">
        <WifiOff class="size-5 shrink-0" aria-hidden="true" />
        <span><b>You are offline.</b> Saved {{ savedAt(page.props.offline) }}. You can look, not change.</span>
    </p>
</template>
