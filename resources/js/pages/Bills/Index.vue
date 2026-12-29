<script setup lang="ts">
import AddLink from '@/components/AddLink.vue';
import BillGroups from '@/components/BillGroups.vue';
import BillsDesk from '@/components/BillsDesk.vue';
import CountStage from '@/components/CountStage.vue';
import Nothing from '@/components/Nothing.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import { hasBills } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import { wide } from '@/lib/wide';
import type { BillsIndexProps } from '@/types';

defineProps<BillsIndexProps>();
const off = useOff();
</script>

<template>
    <BillsDesk v-if="wide" :list="list" stay><CountStage :hero="list.hero" :left="list.left" :to-come="list.auto.coming.length" compact /></BillsDesk>
    <template v-else>
        <PageHeader title="Bills">
            <template #action><AddLink to="/bills/create" label="Add a bill" :quiet="!!list.overdue.length" :off="off" /></template>
        </PageHeader>
        <div class="space-y-7">
            <OfflineBar />
            <BillGroups v-if="hasBills(list)" :list="list" />
            <Nothing v-else title="No bills yet" text="Add the first one." />
        </div>
    </template>
</template>
