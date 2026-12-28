<script setup lang="ts">
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';

defineProps<{ title?: string; text: string }>();
</script>

<template>
    <Empty class="py-16">
        <EmptyHeader>
            <EmptyTitle v-if="title" class="text-xl font-bold">{{ title }}</EmptyTitle>
            <EmptyDescription class="text-base">{{ text }}</EmptyDescription>
        </EmptyHeader>
        <slot />
    </Empty>
</template>
