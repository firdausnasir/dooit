<script setup lang="ts">
// A statement being read: a sheet of paper, a beam of light that crosses it, and the
// eyes that follow along. This is the moment Dooit is for, so it gets a stage.
import Eyes from '@/components/Eyes.vue';

defineProps<{ done: number; of: number; name?: string }>();
const LINES = [72, 100, 58, 90, 44, 84, 66];
</script>

<template>
    <div class="stage rounded-3xl" data-mood="less">
        <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
        <div class="flex items-center gap-4 p-4 sm:p-5">
            <div class="relative h-22 w-16 shrink-0 space-y-1.5 overflow-hidden rounded-lg bg-ink-foreground p-2.5 pt-3" aria-hidden="true">
                <i v-for="(w, i) in LINES" :key="i" class="block h-1 rounded-full bg-ink/25" :style="{ width: `${w}%` }" />
                <span class="absolute inset-x-0 top-1.5 h-1 animate-scan bg-neon shadow-[0_0_14px_3px_var(--neon)] [--scan:4.25rem]" />
            </div>
            <div class="min-w-0 flex-1">
                <p class="eyebrow flex items-center gap-2 text-ink-muted"><Eyes class="text-base" />Reading {{ Math.min(done + 1, of) }} of {{ of }}</p>
                <p class="mt-1.5 truncate font-display text-lg leading-tight font-bold tracking-tight">{{ name ?? 'Your statement' }}</p>
                <div
                    class="mt-3 h-1.5 overflow-hidden rounded-full bg-white/12"
                    role="progressbar"
                    aria-label="Files read"
                    :aria-valuenow="done"
                    aria-valuemin="0"
                    :aria-valuemax="of"
                >
                    <span
                        class="block h-full origin-left rounded-full bg-neon transition-transform duration-500 ease-(--ease-out)"
                        :style="{ transform: `scaleX(${Math.max(0.03, done / of)})` }"
                    />
                </div>
            </div>
        </div>
    </div>
</template>
