<script setup lang="ts">
// Bills on a desktop: the table on the left, and at the right of it the count with the
// pools, one bill or the form. The table stays when he goes from one to the other.
import AddLink from '@/components/AddLink.vue';
import BillTable from '@/components/BillTable.vue';
import Nothing from '@/components/Nothing.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import Split from '@/components/Split.vue';
import { hasBills } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import type { BillsList } from '@/types';

/** on: the bill that is open. tab: what the page is called. quiet: Add is not the one thing to press. */
defineProps<{ list: BillsList; on?: number; tab?: string; quiet?: boolean; adding?: boolean; stay?: boolean }>();
const off = useOff();
</script>

<template>
    <PageHeader title="Bills" :tab="tab">
        <template #action><AddLink to="/bills/create" label="Add a bill" :quiet="quiet || !!list.overdue.length" :off="off || adding" /></template>
    </PageHeader>
    <OfflineBar class="mb-6" />
    <Split :stay="stay">
        <template #aside><slot /></template>
        <BillTable v-if="hasBills(list)" :list="list" :on="on" />
        <Nothing v-else title="No bills yet" text="Add the first one." />
    </Split>
</template>
