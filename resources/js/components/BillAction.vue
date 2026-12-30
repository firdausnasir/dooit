<script setup lang="ts">
// The one thing to press on a bill, at the right end of its row: the tick, "Not paid?" on
// a payment that is only assumed, or Undo on a paid one. One that will pay by itself has
// nothing to press, and says so in the place of the ring.
import Tick from '@/components/Tick.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { pay, rowOf } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import { pressed } from '@/lib/settle';
import type { BillRow } from '@/types';

defineProps<{ row: BillRow; quiet?: boolean }>();
const off = useOff();
</script>

<template>
    <Tick v-if="row.tick" :tick="row.tick" :name="row.name" :quiet="quiet" :off="off" :done="pressed.includes(rowOf(row.id))" @press="pay(row.name, row.tick)" />
    <Button v-else-if="row.notPaid" variant="quiet" size="text" :disabled="off" :aria-label="`Not paid? ${row.name}`" @click="act(row.notPaid, `${row.name} is still assumed paid`)"
        >Not paid?</Button
    >
    <Button v-else-if="row.undo" variant="quiet" size="text" :disabled="off" :aria-label="`Undo: ${row.name}`" @click="act(row.undo, `${row.name} is still paid`)">Undo</Button>
    <span v-else-if="row.byItself" class="grid h-12 w-12 place-items-center text-xs font-semibold text-muted-foreground"
        ><span class="rounded-full bg-muted px-2.5 py-1" aria-hidden="true">Auto</span><span class="sr-only">Pays by itself</span></span
    >
</template>
