<script setup lang="ts">
// It moves at once, and goes back when the server did not agree.
import { ref } from 'vue';
import type { Component } from 'vue';
import Row from '@/components/Row.vue';
import { Switch } from '@/components/ui/switch';

const props = defineProps<{ title: string; small?: string; icon?: Component; on: boolean; change: (on: boolean) => Promise<unknown> }>();
const asked = ref<boolean | null>(null);

async function turn(on: boolean) {
    asked.value = on;
    await props.change(on);
    asked.value = null;
}
</script>

<template>
    <Row :title="title" :small="small" :icon="icon">
        <template #end><Switch :aria-label="title" class="origin-right scale-125" :model-value="asked ?? on" @update:model-value="turn" /></template>
    </Row>
</template>
