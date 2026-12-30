<script setup lang="ts">
// Overdue, on top until he handles it. Catch up clears all of it at once.
import BillRow from '@/components/BillRow.vue';
import GroupHead from '@/components/GroupHead.vue';
import Rows from '@/components/Rows.vue';
import { Button } from '@/components/ui/button';
import { catchUpAll } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import type { BillRow as Bill, CatchUp } from '@/types';

defineProps<{ rows: Bill[]; catchUp: CatchUp | null }>();
const off = useOff();
</script>

<template>
    <Rows move="overdue" loud>
        <template #head>
            <GroupHead title="Overdue" :count="rows.length" look="overdue" :small="catchUp ? `${catchUp.payments} payments` : undefined">
                <Button v-if="catchUp" variant="neon" size="pill" class="px-5" :disabled="off" @click="catchUpAll(catchUp)">Catch up</Button>
            </GroupHead>
        </template>
        <BillRow v-for="row in rows" :key="row.id" :row="row" group="overdue" look="overdue" />
    </Rows>
</template>
