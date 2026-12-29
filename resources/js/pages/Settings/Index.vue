<script setup lang="ts">
import { CalendarDays, ChevronRight, Fingerprint, KeyRound, LogOut, Plus } from '@lucide/vue';
import Band from '@/components/Band.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import { canPasskey } from '@/lib/passkey';
import { logout } from '@/lib/session';
import type { Passkey, SettingsIndexProps } from '@/types';

defineProps<SettingsIndexProps>();
const off = useOff();
const remove = ({ id, added }: Passkey) =>
    show({ kind: 'delete', what: `The passkey added ${added}`, onYes: () => void act({ method: 'delete', url: `/settings/passkeys/${id}` }, 'The passkey is still there') });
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
        <Rows v-if="canPasskey || passkeys.length">
            <Row v-for="key in passkeys" :key="key.id" :icon="Fingerprint" :title="key.name" :small="`Added ${key.added}`">
                <template #action
                    ><Button variant="quiet" size="text" class="mr-2" :disabled="off" :aria-label="`Delete the passkey added ${key.added}`" @click="remove(key)"
                        >Delete</Button
                    ></template
                >
            </Row>
            <Row v-if="canPasskey" :icon="Plus" title="Add a passkey" small="Log in without the password" :off="off" @press="show({ kind: 'passkey' })" />
        </Rows>
        <Rows>
            <Row :icon="KeyRound" title="Change password" :off="off" @press="show({ kind: 'password' })" />
            <Row :icon="LogOut" title="Log out" small="Removes saved pages and drafts from this device" @press="logout()" />
        </Rows>
    </Split>
</template>
