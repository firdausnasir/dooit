<script setup lang="ts">
import BillDetails from '@/components/BillDetails.vue';
import BillsDesk from '@/components/BillsDesk.vue';
import EditLink from '@/components/EditLink.vue';
import ItemHeader from '@/components/ItemHeader.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import { wide } from '@/lib/wide';
import type { BillsShowProps } from '@/types';

defineProps<BillsShowProps>();
</script>

<template>
    <BillsDesk v-if="wide" :list="list" :on="bill.row.id" :tab="bill.row.name" quiet>
        <ItemHeader :title="bill.row.name" back="/bills" label="Back to all bills"><EditLink :to="`/bills/${bill.row.id}/edit`" /></ItemHeader>
        <BillDetails :key="bill.row.id" :bill="bill" />
    </BillsDesk>
    <template v-else>
        <PageHeader :title="bill.row.name" back="/bills">
            <template #action><EditLink :to="`/bills/${bill.row.id}/edit`" /></template>
        </PageHeader>
        <div class="space-y-6">
            <OfflineBar />
            <BillDetails :bill="bill" />
        </div>
    </template>
</template>
