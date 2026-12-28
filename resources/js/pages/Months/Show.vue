<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from '@lucide/vue';
import MonthDetails from '@/components/MonthDetails.vue';
import PageHeader from '@/components/PageHeader.vue';
import { Button } from '@/components/ui/button';
import { monthPath } from '@/lib/text';
import type { Month } from '@/types';

defineProps<{ month: Month }>();
</script>

<template>
    <PageHeader :title="month.name" back="/">
        <template #action>
            <Button
                v-for="step in [
                    { ref: month.before, name: 'Month before', icon: ChevronLeft },
                    { ref: month.after, name: 'Month after', icon: ChevronRight },
                ]"
                :key="step.name"
                variant="secondary"
                size="icon-lg"
                class="rounded-full"
                :disabled="!step.ref"
                :as-child="!!step.ref"
                :aria-label="step.name"
            >
                <Link v-if="step.ref" :href="monthPath(step.ref)" prefetch replace :aria-label="step.name"><component :is="step.icon" aria-hidden="true" /></Link>
                <component :is="step.icon" v-else aria-hidden="true" />
            </Button>
        </template>
    </PageHeader>
    <MonthDetails :key="month.ref" :month="month" class="mx-auto max-w-2xl" />
</template>
