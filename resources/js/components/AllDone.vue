<script setup lang="ts">
// Nothing left: the ring is ticked, and there is nothing under it.
import { Check } from '@lucide/vue';

defineProps<{ title: string; small?: string }>();
</script>

<template>
    <div class="panel flex min-h-18 items-center gap-3 px-4">
        <span class="grid size-10 shrink-0 place-items-center rounded-full bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset">
            <Check class="size-5" stroke-width="3" aria-hidden="true" />
        </span>
        <p class="text-base leading-snug font-semibold">{{ title }}<span v-if="small" class="block text-[13px] font-normal text-muted-foreground">{{ small }}</span></p>
    </div>
</template>
