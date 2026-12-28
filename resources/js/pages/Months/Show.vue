<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { ChevronLeft, ChevronRight } from '@lucide/vue';
import MonthDetails from '@/components/MonthDetails.vue';
import MonthHero from '@/components/MonthHero.vue';
import PageHeader from '@/components/PageHeader.vue';
import { Button } from '@/components/ui/button';
import { monthPath } from '@/lib/text';
import type { Month } from '@/types';

defineProps<{ month: Month }>();
</script>

<template>
    <PageHeader :title="month.name" back="/" wide>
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
    <div :key="month.ref" class="mx-auto grid max-w-2xl items-start gap-4 lg:max-w-none lg:grid-cols-12 lg:gap-5">
        <MonthHero :month="month" class="animate-rise lg:col-span-7" />
        <div class="space-y-4 lg:col-span-5 lg:space-y-5 *:animate-rise"><MonthDetails :month="month" /></div>
    </div>
</template>
