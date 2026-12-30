<script setup lang="ts">
// One bill in a list on a phone. The name opens the bill. Its date stands in front, as
// loud as the bill is, or a check when it is paid. A bill that is assumed paid has two lines, so that "Not paid?" never meets a long name or a
// large amount. group and the bill name the row for lib/settle.ts.
import { Link } from '@inertiajs/vue3';
import BillAction from '@/components/BillAction.vue';
import DateTile from '@/components/DateTile.vue';
import Money from '@/components/Money.vue';
import Name from '@/components/Name.vue';
import Row from '@/components/Row.vue';
import { unbroken } from '@/lib/day';
import type { Look } from '@/lib/bills';
import type { BillRow } from '@/types';

defineProps<{ row: BillRow; group: string; look?: Look }>();
</script>

<template>
    <li v-if="row.notPaid" class="px-4 pt-1 pb-1.5" :data-move="`${group}-${row.id}`">
        <Link
            :href="`/bills/${row.id}`"
            view-transition
            class="flex min-h-11 items-center justify-between gap-3 rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
            <span class="min-w-0 text-base leading-snug font-medium"><Name :name="row.name" /></span>
            <Money :value="row.amount" class="shrink-0" />
        </Link>
        <div class="-mt-2.5 flex min-h-11 items-center justify-between gap-3">
            <p class="text-[13px] leading-snug text-muted-foreground">{{ row.date }}</p>
            <BillAction :row="row" />
        </div>
    </li>
    <Row v-else :title="row.name" :strong="look === 'overdue' || look === 'now'" :to="`/bills/${row.id}`" :data-move="`${group}-${row.id}`">
        <template v-if="look" #lead><DateTile :tile="row.tile" :look="look" /></template>
        <template #small>
            <b v-if="row.when" class="font-semibold text-foreground">{{ unbroken(row.when) }}</b
            ><template v-if="row.when && row.date"
                ><span class="min-[360px]:sr-only">, {{ unbroken(row.date) }}</span
                ><span v-if="row.tile?.week" class="max-[359px]:hidden" aria-hidden="true">, {{ row.tile.week }}</span></template
            ><template v-else>{{ unbroken(row.date) }}</template>
            <span v-if="row.also" class="block">{{ unbroken(row.also) }}</span>
        </template>
        <template #end><Money :value="row.amount" :last="row.tick?.last" :class="{ 'font-semibold': row.amount && (look === 'overdue' || look === 'now') }" /></template>
        <template #action><BillAction :row="row" :quiet="look === 'later'" :class="{ 'mr-1.5': row.undo }" /></template>
    </Row>
</template>
