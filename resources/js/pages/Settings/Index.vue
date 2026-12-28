<script setup lang="ts">
import { usePage } from '@inertiajs/vue3';
import { ArrowRightLeft, CalendarDays, DatabaseBackup, FileSpreadsheet, KeyRound, Lock, LogOut, Monitor, Moon, Smartphone, Sun, Tag } from '@lucide/vue';
import { computed, onMounted, ref } from 'vue';
import Band from '@/components/Band.vue';
import Modal from '@/components/Modal.vue';
import PasswordField from '@/components/PasswordField.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import SwitchRow from '@/components/SwitchRow.vue';
import { Button } from '@/components/ui/button';
import { act, say, send } from '@/lib/act';
import { choose } from '@/lib/dialogs';
import { noticeChange } from '@/lib/fresh';
import { canKeep, isKeeping, setKeeping } from '@/lib/offline';
import { logout } from '@/lib/session';
import { ordinal } from '@/lib/text';

const props = defineProps<{ cycleDay: number; cycleText: string; stored: string; keyMissing: boolean; passwords: number; shops: number; transfers: number }>();

// "43 statements, 745 transactions" becomes two counts with their names.
const kept = computed(() => props.stored.split(', ').map((part) => part.split(' ')));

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

// The password is changed in a dialog, so it is never left typed on a page.
const user = computed(() => usePage().props.auth?.user);
const changing = ref(false);
const busy = ref(false);
// What is wrong, next to the field it is about. other is a problem with no field, such
// as a server that does not answer.
const problems = ref<Record<string, string>>({});
const form = ref({ current_password: '', password: '', password_confirmation: '' });
function startChange() {
    form.value = { current_password: '', password: '', password_confirmation: '' };
    problems.value = {};
    changing.value = true;
}
async function change() {
    if (busy.value) return;
    busy.value = true;
    const sent = await send({ method: 'put', url: '/settings/password', data: form.value });
    busy.value = false;
    problems.value = sent.problem && !Object.keys(sent.errors).length ? { other: sent.problem } : sent.errors;
    if (sent.problem) return;
    changing.value = false;
    say(sent.text || 'Password changed');
}
</script>

<template>
    <PageHeader title="Settings" />
    <Split>
        <template #aside>
            <Band label="Kept on your own server">
                It all stays with <span class="text-mood">you</span>.
                <template #below>
                    <dl class="grid grid-cols-2 gap-3">
                        <div v-for="[count, ...name] in kept" :key="name.join()" class="frost rounded-2xl px-4 py-3.5">
                            <dd class="text-3xl font-bold text-ink-foreground tabular-nums sm:text-4xl">{{ count }}</dd>
                            <dt class="eyebrow mt-1 text-ink-muted">{{ name.join(' ') }}</dt>
                        </div>
                    </dl>
                </template>
            </Band>
        </template>
        <Rows>
            <Row :icon="CalendarDays" chevron title="Cycle starts on the" :small="cycleText" :value="ordinal(cycleDay)" @press="pickDay" />
            <Row :icon="Moon" title="Theme" small="On this device">
                <template #end>
                    <div role="group" aria-label="Theme" class="relative flex rounded-full bg-muted p-1">
                        <span
                            class="absolute inset-y-1 left-1 w-11 rounded-full bg-primary transition-transform duration-300 ease-(--ease-out)"
                            :style="{ transform: `translateX(${THEMES.findIndex((t) => t.value === theme) * 100}%)` }"
                            aria-hidden="true"
                        />
                        <button
                            v-for="t in THEMES"
                            :key="t.value"
                            type="button"
                            :aria-pressed="theme === t.value"
                            :aria-label="t.title"
                            :title="t.title"
                            class="relative grid h-9 w-11 place-items-center rounded-full text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 aria-pressed:text-primary-foreground"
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
            <SwitchRow v-if="canKeep" :icon="Smartphone" title="Offline copy" small="Last numbers, on this device" :on="keeping" :change="keep" />
            <Row href="/api/export.csv" :icon="FileSpreadsheet" title="Spreadsheet" small="Every transaction, as CSV" />
            <Row href="/api/backup" :icon="DatabaseBackup" title="Backup" small="The whole database" />
        </Rows>
        <Rows v-if="user" title="Your login">
            <Row :title="user.name" small="Logged in on this device">
                <template #end>
                    <span
                        class="grid size-10 place-items-center rounded-full bg-neon text-lg font-extrabold text-neon-foreground ring-1 ring-neon-edge ring-inset"
                        aria-hidden="true"
                        >{{ user.name.slice(0, 1).toUpperCase() }}</span
                    >
                </template>
            </Row>
            <Row :icon="KeyRound" chevron title="Change password" small="Logs out your other devices" @press="startChange" />
            <Row :icon="LogOut" title="Log out" small="Also removes the offline copy from this device" @press="logout()" />
        </Rows>
        <Modal v-model:open="changing" title="Change password">
            <form id="change-password" class="space-y-5 px-1 pt-1" novalidate @submit.prevent="change">
                <PasswordField v-model="form.current_password" label="Password now" name="current_password" autocomplete="current-password" :error="problems.current_password" />
                <PasswordField v-model="form.password" label="New password" name="password" autocomplete="new-password" :error="problems.password" />
                <PasswordField
                    v-model="form.password_confirmation"
                    label="New password, again"
                    name="password_confirmation"
                    autocomplete="new-password"
                    :error="problems.password_confirmation ?? problems.other"
                />
            </form>
            <template #footer>
                <Button variant="secondary" size="lg" type="button" @click="changing = false">Keep it</Button>
                <Button size="lg" type="submit" form="change-password" :disabled="busy">Change</Button>
            </template>
        </Modal>
    </Split>
</template>
