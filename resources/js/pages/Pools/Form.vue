<script setup lang="ts">
import PoolEditor from '@/components/PoolEditor.vue';
import PoolsDesk from '@/components/PoolsDesk.vue';
import { wide } from '@/lib/wide';
import type { PoolsFormProps } from '@/types';

defineProps<PoolsFormProps>();
</script>

<template>
    <PoolsDesk v-if="wide" :list="list" :on="form.id ?? undefined" :tab="form.id ? 'Edit pool' : 'Add a pool'" adding><PoolEditor :form="form" /></PoolsDesk>
    <PoolEditor v-else :form="form" />
</template>
