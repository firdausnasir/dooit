<script setup lang="ts">
import BillEditor from '@/components/BillEditor.vue';
import BillsDesk from '@/components/BillsDesk.vue';
import { wide } from '@/lib/wide';
import type { BillsFormProps } from '@/types';

defineProps<BillsFormProps>();
</script>

<template>
    <BillsDesk v-if="wide" :list="list" :on="form.id ?? undefined" :tab="form.id ? 'Edit bill' : 'Add a bill'" adding><BillEditor :form="form" /></BillsDesk>
    <BillEditor v-else :form="form" />
</template>
