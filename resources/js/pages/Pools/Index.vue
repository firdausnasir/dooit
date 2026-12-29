<script setup lang="ts">
import AddLink from '@/components/AddLink.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import PoolLists from '@/components/PoolLists.vue';
import PoolStage from '@/components/PoolStage.vue';
import PoolsDesk from '@/components/PoolsDesk.vue';
import { useOff } from '@/lib/offline';
import { wide } from '@/lib/wide';
import type { PoolsIndexProps } from '@/types';

defineProps<PoolsIndexProps>();
const off = useOff();
</script>

<template>
    <PoolsDesk v-if="wide" :list="list" stay><PoolStage :list="list" /></PoolsDesk>
    <template v-else>
        <PageHeader title="Pools">
            <template #action><AddLink to="/pools/create" label="Add a pool" :off="off" /></template>
        </PageHeader>
        <div class="space-y-7">
            <OfflineBar />
            <PoolLists :list="list" />
        </div>
    </template>
</template>
