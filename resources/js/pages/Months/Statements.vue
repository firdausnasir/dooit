<script setup lang="ts">
import { CreditCard } from '@lucide/vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { show } from '@/lib/dialogs';
import { Ask } from '@/lib/icons';
import { monthPath, pathOf } from '@/lib/text';
import type { Month } from '@/types';

defineProps<{ month: Month }>();
</script>

<template>
    <PageHeader title="Statements" :small="month.name" :back="monthPath(month.ref)" />
    <Rows class="mx-auto max-w-2xl">
        <Row
            v-for="s in month.statements"
            :key="s.id"
            :to="pathOf('cards', s.id)"
            :icon="CreditCard"
            :title="s.name"
            :tag="s.missing ? 'Missing' : null"
            :small="`${s.line}. ${s.text}`"
        />
        <Row v-if="month.payment" :icon="Ask" look chevron title="A card that is not here" :small="month.payment.text" @press="show({ kind: 'add' })" />
    </Rows>
</template>
