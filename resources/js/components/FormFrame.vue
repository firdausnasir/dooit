<script setup lang="ts">
// The form of a bill or a pool. On a desktop a box beside the list. On a phone a page of
// its own, with its buttons always in reach at the bottom instead of the menu.
import ItemHeader from '@/components/ItemHeader.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import { wide } from '@/lib/wide';

defineProps<{ title: string; back: string; label: string }>();
defineEmits<{ submit: [] }>();
</script>

<template>
    <form novalidate @submit.prevent="$emit('submit')">
        <section v-if="wide" class="panel p-6">
            <ItemHeader :title="title" :back="back" :label="label"><slot name="note" /></ItemHeader>
            <div class="mt-5 space-y-5"><slot /></div>
            <div class="mt-6 flex gap-3 *:flex-1"><slot name="foot" /></div>
        </section>
        <template v-else>
            <PageHeader :title="title" :back="back">
                <template #action><slot name="note" /></template>
            </PageHeader>
            <div class="space-y-5"><OfflineBar /><slot /></div>
            <div class="fixed inset-x-0 bottom-0 z-30 border-t bg-background">
                <div class="mx-auto flex max-w-7xl gap-3 px-4 pt-3 pb-[max(1rem,env(safe-area-inset-bottom))] *:flex-1 sm:px-6"><slot name="foot" /></div>
            </div>
        </template>
    </form>
</template>
