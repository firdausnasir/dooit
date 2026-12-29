<script setup lang="ts">
// Beside the pools on a desktop: what there is still to put in, all together.
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import { isAllIn } from '@/lib/pools';
import type { PoolsList } from '@/types';

const props = defineProps<{ list: PoolsList }>();
const active = computed(() => props.list.ask.length + props.list.others.length);
const allIn = computed(() => isAllIn(props.list));
const words = computed(() => {
    if (allIn.value) return 'Nothing left to put in';
    if (!active.value) return 'What are you saving for?';
    return active.value === 1 ? 'One pool' : `${active.value} pools`;
});
</script>

<template>
    <section class="stage flex min-h-95 flex-col justify-between rounded-[2.25rem] p-8" :data-mood="allIn ? 'less' : 'calm'" :style="{ viewTransitionName: 'stage' }">
        <Aurora />
        <div class="flex h-11 items-center justify-end"><Eyes class="text-[2.25rem]" /></div>
        <div v-if="list.total">
            <Amount :value="list.total" look="stage" class="[--most:7rem]" />
            <p class="mt-5 text-[2rem] leading-tight font-semibold">to put into {{ list.ask.length }} {{ list.ask.length === 1 ? 'pool' : 'pools' }}</p>
            <p class="mt-2 text-lg text-ink-muted">until {{ list.cycle.until }}</p>
        </div>
        <p v-else class="text-[3.5rem] leading-[1.05] font-bold">{{ words }}</p>
    </section>
</template>
