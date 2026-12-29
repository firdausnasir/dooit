<script setup lang="ts">
import { CalendarDays, ChevronRight, KeyRound, LogOut } from '@lucide/vue';
import Band from '@/components/Band.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import { logout } from '@/lib/session';
import type { SettingsIndexProps } from '@/types';

defineProps<SettingsIndexProps>();
const off = useOff();
</script>

<template>
    <PageHeader title="Settings" />
    <OfflineBar class="mb-6" />
    <Split>
        <template #aside><Band top="Your cycle now" eyes>{{ cycle.span }}</Band></template>
        <Rows>
            <Row :icon="CalendarDays" title="Your cycle starts on" :off="off" @press="show({ kind: 'cycle' })">
                <template #end><span class="amount">day {{ cycle.day }}</span><ChevronRight v-if="!off" class="size-4 text-quiet" aria-hidden="true" /></template>
            </Row>
        </Rows>
        <Rows>
            <Row :icon="KeyRound" title="Change password" :off="off" @press="show({ kind: 'password' })" />
            <Row :icon="LogOut" title="Log out" small="Removes saved pages and drafts from this device" @press="logout()" />
        </Rows>
    </Split>
</template>
