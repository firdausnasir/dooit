<script setup lang="ts">
// Where the messages of lib/act.ts appear: at the bottom, so that the title and Add stay
// free, and above whatever stands there already. low is how far, in pixels.
import { Toaster } from '@/components/ui/sonner';

defineProps<{ low: number }>();
</script>

<template>
    <Toaster
        position="bottom-center"
        :style="{ '--width': '28rem' }"
        :offset="{ bottom: `calc(${low}px + env(safe-area-inset-bottom))` }"
        :mobile-offset="{ bottom: `calc(${low}px + env(safe-area-inset-bottom))` }"
    />
</template>
