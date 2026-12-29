<script setup lang="ts">
import { Button } from '@/components/ui/button';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import type { PoolRow } from '@/types';

defineProps<{ pool: PoolRow }>();
const off = useOff();
</script>

<template>
    <Button
        variant="quiet"
        size="text"
        :disabled="off"
        :aria-label="`Other amount, into ${pool.name}`"
        class="shrink text-left whitespace-normal"
        @click="show({ kind: 'put', pool })"
        >Other amount</Button
    >
</template>
