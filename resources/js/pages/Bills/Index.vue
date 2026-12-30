<script setup lang="ts">
// The first screen, and the one Dooit is for: every bill, by what it needs from him. The
// pools come after all of them, and nothing about a pool is as large as the bills.
import { Head } from '@inertiajs/vue3';
import AddLink from '@/components/AddLink.vue';
import BillGroups from '@/components/BillGroups.vue';
import BillsDesk from '@/components/BillsDesk.vue';
import CountStage from '@/components/CountStage.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import Savings from '@/components/Savings.vue';
import { useOff } from '@/lib/offline';
import { wide } from '@/lib/wide';
import type { BillsIndexProps } from '@/types';

defineProps<BillsIndexProps>();
const off = useOff();
</script>

<template>
    <BillsDesk v-if="wide" :list="list" :stay="savings.rows.length < 4">
        <CountStage :hero="list.hero" :left="list.left" />
        <Savings :savings="savings" />
    </BillsDesk>
    <template v-else>
        <Head title="Bills" />
        <CountStage :hero="list.hero" :left="list.left">
            <AddLink to="/bills/create" label="Add a bill" :quiet="!!list.overdue.length" :off="off" />
        </CountStage>
        <div class="mt-5 space-y-6">
            <OfflineBar />
            <BillGroups :list="list" />
            <Savings :savings="savings" />
        </div>
    </template>
</template>
