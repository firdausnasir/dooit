<script setup lang="ts">
// Pools on a desktop: the lists on the left, and at the right of them the total, one pool
// or the form. The lists stay when he goes from one to the other.
import AddLink from '@/components/AddLink.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import PoolLists from '@/components/PoolLists.vue';
import Split from '@/components/Split.vue';
import { useOff } from '@/lib/offline';
import type { PoolsList } from '@/types';

defineProps<{ list: PoolsList; on?: number; tab?: string; quiet?: boolean; adding?: boolean; stay?: boolean }>();
const off = useOff();
</script>

<template>
    <PageHeader title="Pools" :tab="tab">
        <template #action><AddLink to="/pools/create" label="Add a pool" :quiet="quiet" :off="off || adding" /></template>
    </PageHeader>
    <OfflineBar class="mb-6" />
    <Split :stay="stay">
        <template #aside><slot /></template>
        <PoolLists :list="list" :on="on" />
    </Split>
</template>
