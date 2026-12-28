<script setup lang="ts">
// The two o's of the name are a pair of eyes: Dooit keeps an eye on your duit. They follow
// the pointer, look around by themselves on a phone, blink, and shut while a password is
// typed. Their size is the size of the text around them.
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { gaze } from '@/lib/eyes';

const root = ref<HTMLElement>();
const at = ref<{ x: number; y: number } | null>(null);
let frame = 0;

function follow(e: PointerEvent) {
    if (frame) return;
    frame = requestAnimationFrame(() => {
        frame = 0;
        const box = root.value?.getBoundingClientRect();
        if (!box) return;
        const dx = e.clientX - (box.left + box.width / 2);
        const dy = e.clientY - (box.top + box.height / 2);
        const far = Math.hypot(dx, dy) || 1;
        const reach = Math.min(1, far / 140) * 0.2;
        at.value = { x: (dx / far) * reach, y: (dy / far) * reach };
    });
}

const pupil = computed(() => {
    if (gaze.value === 'down') return { transform: 'translate(0, 0.22em)' };
    return at.value ? { transform: `translate(${at.value.x}em, ${at.value.y}em)` } : undefined;
});

onMounted(() => {
    if (matchMedia('(pointer: fine)').matches) addEventListener('pointermove', follow, { passive: true });
});
onUnmounted(() => {
    removeEventListener('pointermove', follow);
    cancelAnimationFrame(frame);
});
</script>

<template>
    <span ref="root" class="inline-flex gap-[0.12em]" aria-hidden="true">
        <span
            v-for="eye in 2"
            :key="eye"
            class="grid size-[1em] place-items-center rounded-full bg-neon ring-1 ring-neon-edge transition-transform duration-200 ease-(--ease-out) ring-inset"
            :class="gaze === 'shut' ? 'scale-y-[0.1]' : 'animate-blink'"
        >
            <span
                class="relative size-[0.42em] rounded-full bg-neon-foreground transition-[transform,opacity] duration-150 ease-out"
                :class="{ 'animate-glance': !pupil, 'opacity-0': gaze === 'shut' }"
                :style="pupil"
            >
                <span class="absolute top-[16%] left-[18%] size-[28%] rounded-full bg-white/90" />
            </span>
        </span>
    </span>
</template>
