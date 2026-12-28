<script setup lang="ts">
// The top of a page that has no number of its own: the stage of a month, smaller, with
// the eyes and one sentence in Dooit's voice. The default slot is that sentence, and
// below is what explains it.
import Eyes from '@/components/Eyes.vue';

defineProps<{ label: string; mood?: 'less' | 'more' }>();
</script>

<template>
    <section class="stage animate-rise rounded-[2rem] p-5 sm:p-8" :data-mood="mood" :style="{ viewTransitionName: 'stage' }">
        <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
        <div class="flex items-center justify-between gap-4">
            <p class="eyebrow min-w-0 truncate text-ink-muted">{{ label }}</p>
            <Eyes class="shrink-0 text-[2rem]" />
        </div>
        <p class="voice mt-9 text-[clamp(2.25rem,10vw,3.5rem)] leading-[1.02] text-balance"><slot /></p>
        <div v-if="$slots.below" class="mt-6 text-[15px] leading-relaxed text-pretty text-ink-muted"><slot name="below" /></div>
    </section>
</template>
