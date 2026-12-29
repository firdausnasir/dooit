<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import Back from '@/components/Back.vue';

defineProps<{ title: string; tab?: string; back?: string }>();
</script>

<template>
    <Head :title="tab ?? title" />
    <header class="-mx-4 mb-3 px-4 pt-[max(0.5rem,env(safe-area-inset-top))] sm:-mx-6 sm:px-6 lg:mx-0 lg:mb-6 lg:p-0">
        <div class="flex min-h-16 items-center gap-3">
            <Back v-if="back" :to="back" />
            <h1 tabindex="-1" class="min-w-0 flex-1 py-2 text-[1.7rem] leading-tight font-extrabold wrap-anywhere outline-none lg:text-4xl">{{ title }}</h1>
            <slot name="action" />
        </div>
    </header>
</template>
