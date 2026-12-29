<script setup lang="ts">
// Something went wrong with what he is filling in. What he typed is still there.
import { TriangleAlert, WifiOff } from '@lucide/vue';

defineProps<{ strong: string; text: string; away?: boolean }>();
</script>

<template>
    <p role="alert" class="flex min-h-14 items-center gap-3 rounded-2xl bg-more/15 px-4 py-2 text-[15px] leading-snug ring-1 ring-more/60">
        <component :is="away ? WifiOff : TriangleAlert" class="size-5 shrink-0" aria-hidden="true" />
        <span><b>{{ strong }}</b> {{ text }}</span>
    </p>
</template>
