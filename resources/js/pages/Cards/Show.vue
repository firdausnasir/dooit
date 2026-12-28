<script setup lang="ts">
import { Trash2 } from '@lucide/vue';
import { computed, ref } from 'vue';
import PageHeader from '@/components/PageHeader.vue';
import PayCard from '@/components/PayCard.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import SwitchRow from '@/components/SwitchRow.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { confirm, show } from '@/lib/dialogs';
import { sharedName } from '@/lib/text';
import type { Card, Statement } from '@/types';

const props = defineProps<{ card: Card }>();
const FIRST = 12;
const all = ref(false);
const statements = computed(() => (all.value || props.card.statements.length <= FIRST + 1 ? props.card.statements : props.card.statements.slice(0, FIRST)));

const url = computed(() => `/cards/${props.card.id}`);
const use = (inUse: boolean) => act({ method: 'patch', url: url.value, data: { inUse } }, { method: 'patch', url: url.value, data: { inUse: !inUse } });
const remove = (s: Statement) =>
    confirm({
        title: 'Delete this statement?',
        text: `${s.span}. Its ${s.text} leave every total${s.shared.length ? `, for ${s.shared.join(' and ')} too` : ''}. To get them back, add the PDF again.`,
        yes: 'Delete',
        onYes: () => act({ method: 'delete', url: `/statements/${s.id}?card=${props.card.id}` }),
    });
</script>

<template>
    <PageHeader :title="card.name" :small="card.line" back="/cards">
        <template #action><Button variant="secondary" size="lg" class="h-11 px-5" @click="show({ kind: 'card', card })">Edit</Button></template>
    </PageHeader>
    <Split>
        <template #aside>
            <div class="max-lg:mx-auto max-lg:max-w-md" :style="{ viewTransitionName: sharedName('card', card.id) }">
                <PayCard
                    :name="card.name"
                    :line="card.line"
                    :account="card.kind === 'account'"
                    :resting="!card.inUse"
                    :tag="card.missing ? 'Missing' : card.differs ? 'Check' : null"
                />
            </div>
            <Rows><SwitchRow :title="`I still use this ${card.kind}`" :small="card.text" :on="card.inUse" :change="use" /></Rows>
        </template>
        <Rows title="Statements">
            <Row v-for="s in statements" :key="s.id" :title="s.span" :small="s.differs ? 'Total differs from its PDF. Check it by hand' : s.text" :tag="s.differs ? 'Check' : null">
                <template #end>
                    <Button variant="ghost" size="icon-lg" class="-mr-2 rounded-full text-muted-foreground" :aria-label="`Delete statement ${s.span}`" @click="remove(s)"
                        ><Trash2 aria-hidden="true"
                    /></Button>
                </template>
            </Row>
            <Row v-if="statements.length < card.statements.length" :title="`Show all ${card.statements.length}`" class="font-semibold text-primary" @press="all = true" />
        </Rows>
    </Split>
</template>
