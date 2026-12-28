<script setup lang="ts">
// One month. Moving to another month keeps this page where it is, so the number rolls
// on, the tiles move to their new places and the light changes colour.
import { Head } from '@inertiajs/vue3';
import MonthStage from '@/components/MonthStage.vue';
import Mosaic from '@/components/Mosaic.vue';
import Wallet from '@/components/Wallet.vue';
import type { Month, MonthRow } from '@/types';

defineProps<{ month: Month; months: MonthRow[] }>();
</script>

<template>
    <Head :title="month.name" />
    <div class="space-y-4 lg:space-y-6">
        <MonthStage :month="month" :months="months" class="animate-rise" />
        <div class="grid items-start gap-4 lg:grid-cols-12 lg:gap-6 *:animate-rise">
            <Mosaic :month="month" class="lg:col-span-8" />
            <Wallet :month="month" class="lg:col-span-4" />
        </div>
    </div>
</template>
