<script setup lang="ts">
// Overdue, on top until he handles it. Catch up clears all of it at once.
import BillRow from '@/components/BillRow.vue';
import Rows from '@/components/Rows.vue';
import { Button } from '@/components/ui/button';
import { catchUpAll } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import type { BillRow as Bill, CatchUp } from '@/types';

defineProps<{ rows: Bill[]; catchUp: CatchUp | null }>();
const off = useOff();
</script>

<template>
    <Rows move="overdue">
        <template #head>
            <div class="mb-2.5 flex min-h-11 items-center justify-between gap-3 px-4">
                <div>
                    <h2 class="flex items-center gap-2 text-[17px] font-bold"><span class="size-2.5 rounded-full bg-more" aria-hidden="true" />Overdue</h2>
                    <p v-if="catchUp" class="text-[13px] text-muted-foreground">{{ catchUp.bills }} bills, {{ catchUp.payments }} payments</p>
                </div>
                <Button v-if="catchUp" variant="neon" size="pill" class="px-5" :disabled="off" @click="catchUpAll(catchUp)">Catch up</Button>
            </div>
        </template>
        <BillRow v-for="row in rows" :key="row.id" :row="row" group="overdue" />
    </Rows>
</template>
