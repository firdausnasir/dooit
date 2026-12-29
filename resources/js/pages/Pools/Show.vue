<script setup lang="ts">
import EditLink from '@/components/EditLink.vue';
import ItemHeader from '@/components/ItemHeader.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import PoolDetails from '@/components/PoolDetails.vue';
import PoolsDesk from '@/components/PoolsDesk.vue';
import { pathOf } from '@/lib/pools';
import { wide } from '@/lib/wide';
import type { PoolsShowProps } from '@/types';

defineProps<PoolsShowProps>();
</script>

<template>
    <PoolsDesk v-if="wide" :list="list" :on="pool.row.id" :tab="pool.row.name" quiet>
        <ItemHeader :title="pool.row.name" back="/pools" label="Back to all pools"><EditLink :to="`${pathOf(pool.row)}/edit`" /></ItemHeader>
        <PoolDetails :key="pool.row.id" :pool="pool" />
    </PoolsDesk>
    <template v-else>
        <PageHeader :title="pool.row.name" back="/pools">
            <template #action><EditLink :to="`${pathOf(pool.row)}/edit`" /></template>
        </PageHeader>
        <div class="space-y-6">
            <OfflineBar />
            <PoolDetails :pool="pool" />
        </div>
    </template>
</template>
