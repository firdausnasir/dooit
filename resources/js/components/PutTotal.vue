<script setup lang="ts">
// "MYR 650.00 to put into 4 pools", on top of the pools that ask for it.
import Amount from '@/components/Amount.vue';

defineProps<{ total: string; pools: number }>();
</script>

<template>
    <div class="space-y-1.5 px-4">
        <h2><Amount :value="total" /></h2>
        <p class="text-[15px] font-medium text-muted-foreground">to put into {{ pools }} {{ pools === 1 ? 'pool' : 'pools' }}</p>
    </div>
</template>
