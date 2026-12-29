<script setup lang="ts">
import BillRow from '@/components/BillRow.vue';
import Fold from '@/components/Fold.vue';
import Rows from '@/components/Rows.vue';
import type { BillRow as Bill } from '@/types';

defineProps<{ rows: Bill[] }>();
</script>

<template>
    <Fold v-if="rows.length" title="Ended" :count="rows.length" data-move="ended">
        <Rows><BillRow v-for="row in rows" :key="row.id" :row="row" group="ended" /></Rows>
    </Fold>
</template>
