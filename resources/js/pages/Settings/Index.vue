<script setup lang="ts">
import { ArrowRightLeft, CalendarDays, DatabaseBackup, FileSpreadsheet, Lock, Monitor, Moon, Server, Smartphone, Sun, Tag } from '@lucide/vue';
import { onMounted, ref } from 'vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import SwitchRow from '@/components/SwitchRow.vue';
import { act, say } from '@/lib/act';
import { choose } from '@/lib/dialogs';
import { noticeChange } from '@/lib/fresh';
import { canKeep, isKeeping, setKeeping } from '@/lib/offline';
import { ordinal } from '@/lib/text';

const props = defineProps<{ cycleDay: number; cycleText: string; stored: string; keyMissing: boolean; passwords: number; shops: number; transfers: number }>();

const url = '/settings/cycle';
const pickDay = () =>
    choose({
        title: 'Cycle starts on the',
        value: String(props.cycleDay),
        options: Array.from({ length: 31 }, (_, i) => ({ value: String(i + 1), title: ordinal(i + 1) })),
        onPick: (day) => act({ method: 'put', url, data: { day: +day } }, { method: 'put', url, data: { day: props.cycleDay } }),
    });

// See public/theme.js. The choice belongs to the device, not to the server.
const THEMES = [
    { value: 'auto', title: 'Automatic', icon: Monitor },
    { value: 'light', title: 'Light', icon: Sun },
    { value: 'dark', title: 'Dark', icon: Moon },
];
const theme = ref(localStorage.getItem('theme') ?? 'auto');
function setTheme(value: string) {
    theme.value = value;
    if (value === 'auto') localStorage.removeItem('theme');
    else localStorage.setItem('theme', value);
    dispatchEvent(new Event('theme'));
}

const keeping = ref(false);
onMounted(async () => {
    keeping.value = await isKeeping();
});
async function keep(on: boolean) {
    await setKeeping(on);
    keeping.value = on;
    if (on) noticeChange();
    say(on ? 'Saved on this device' : 'Removed from this device');
}
</script>

<template>
    <PageHeader title="Settings" />
    <div class="mx-auto max-w-2xl space-y-6">
        <Rows>
            <Row :icon="CalendarDays" chevron title="Cycle starts on the" :small="cycleText" :value="ordinal(cycleDay)" @press="pickDay" />
            <Row :icon="Moon" title="Theme" small="On this device">
                <template #end>
                    <div role="group" aria-label="Theme" class="flex rounded-full bg-muted p-1">
                        <button
                            v-for="t in THEMES"
                            :key="t.value"
                            type="button"
                            :aria-pressed="theme === t.value"
                            :aria-label="t.title"
                            :title="t.title"
                            class="grid h-9 w-11 place-items-center rounded-full text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 aria-pressed:bg-primary aria-pressed:text-primary-foreground"
                            @click="setTheme(t.value)"
                        >
                            <component :is="t.icon" class="size-4.5" aria-hidden="true" />
                        </button>
                    </div>
                </template>
            </Row>
        </Rows>
        <Rows title="Statements">
            <Row
                to="/settings/passwords"
                :icon="Lock"
                title="PDF passwords"
                :small="keyMissing ? 'Key file missing' : 'For locked statements'"
                :value="String(passwords || 'None')"
            />
            <Row v-if="shops" to="/settings/shops" :icon="Tag" title="Shop categories" small="Shops you moved" :value="String(shops)" />
            <Row v-if="transfers" to="/settings/transfers" :icon="ArrowRightLeft" title="Transfers" small="Your answers" :value="String(transfers)" />
        </Rows>
        <Rows title="Your data">
            <Row :icon="Server" title="Kept on your own server" :small="stored" />
            <SwitchRow v-if="canKeep" :icon="Smartphone" title="Offline copy" small="Last numbers, on this device" :on="keeping" :change="keep" />
            <Row href="/api/export.csv" :icon="FileSpreadsheet" title="Spreadsheet" small="Every transaction, as CSV" />
            <Row href="/api/backup" :icon="DatabaseBackup" title="Backup" small="The whole database" />
        </Rows>
    </div>
</template>
