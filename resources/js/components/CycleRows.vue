<script setup lang="ts">
// What Home says last: the bills he does not have to tick, and the days it all counts for.
import { CalendarDays, Landmark } from '@lucide/vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import type { CycleNow, HomeIndexProps } from '@/types';

defineProps<{ auto: HomeIndexProps['auto']; cycle: CycleNow }>();
</script>

<template>
    <Rows move="cycle">
        <Row v-if="auto" :icon="Landmark" :title="`${auto.assumed} of ${auto.all} assumed paid`" small="Bills that pay by themselves" to="/bills" />
        <Row :icon="CalendarDays" :title="cycle.span" :small="`Your cycle. It starts on day ${cycle.day}`" to="/settings" />
    </Rows>
</template>
