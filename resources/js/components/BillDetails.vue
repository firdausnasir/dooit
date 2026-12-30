<script setup lang="ts">
// One bill: when it is due and the one thing to do about it, what was paid before, and
// how it is set up.
import { CalendarOff, Check, Hand, Landmark, Link, NotepadText, Pencil, Repeat, Tag } from '@lucide/vue';
import { computed } from 'vue';
import Band from '@/components/Band.vue';
import LinkButton from '@/components/LinkButton.vue';
import Money from '@/components/Money.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { pay } from '@/lib/bills';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import type { BillPage } from '@/types';

const props = defineProps<{ bill: BillPage }>();
const off = useOff();
const name = computed(() => props.bill.row.name);
const mark = computed(() => {
    const tick = props.bill.stage.tick;
    return tick?.kind === 'many' ? `Mark ${tick.dates.length} paid` : 'Mark paid';
});
</script>

<template>
    <Band :top="bill.stage.top" :mood="bill.stage.mood" :line="bill.stage.line">
        {{ bill.stage.big }}
        <template #foot>
            <Button v-if="bill.stage.tick" variant="neon" size="lg" class="tabular-nums" :disabled="off" @click="pay(name, bill.stage.tick)">
                <Check class="size-5" stroke-width="2.5" aria-hidden="true" />{{ mark }}
            </Button>
            <Button v-if="bill.stage.notPaid" variant="frost" size="lg" :disabled="off" @click="act(bill.stage.notPaid, `${name} is still assumed paid`)">Not paid?</Button>
            <Button v-if="bill.stage.undoNotPaid" variant="frost" size="lg" class="px-3" :disabled="off" @click="act(bill.stage.undoNotPaid, `${name} is still left to pay`)">
                Undo “Not paid?”
            </Button>
        </template>
    </Band>

    <Rows v-if="bill.payments.length" title="Paid before" :count="bill.payments.length">
        <Row v-for="payment in bill.payments" :key="payment.due" :title="payment.label" :small="payment.text" :off="off" @press="show({ kind: 'payment', name, payment })">
            <template #end> <Money :value="payment.amount" none="No amount" /><Pencil v-if="!off" class="size-4 text-quiet" aria-hidden="true" /> </template>
        </Row>
    </Rows>

    <Rows title="About">
        <Row :icon="Repeat" :title="bill.row.repeats" :small="bill.weekend || 'Repeats'" />
        <Row :icon="bill.howPaid === 'I tick it' ? Hand : Landmark" :title="bill.howPaid" small="How it is paid" />
        <Row v-if="bill.row.subscription" :icon="Tag" title="Subscription" />
        <Row v-if="bill.ends && !bill.ended" :icon="CalendarOff" :title="bill.ends" />
        <Row v-if="bill.note?.link" :icon="Link" :title="bill.note.text" small="Opens the page to pay" :out="bill.note.link" />
        <Row v-else-if="bill.note" :icon="NotepadText" :title="bill.note.text" small="Note" />
    </Rows>

    <LinkButton v-if="!bill.ended && !bill.ends" :href="`/bills/${bill.row.id}/edit#end`" variant="secondary" size="lg" class="w-full" :off="off">
        <CalendarOff class="size-4.5" aria-hidden="true" />End this bill
    </LinkButton>
</template>
