<script setup lang="ts">
import { Lock, Trash2 } from '@lucide/vue';
import { ref } from 'vue';
import Band from '@/components/Band.vue';
import PageHeader from '@/components/PageHeader.vue';
import PasswordField from '@/components/PasswordField.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { Button } from '@/components/ui/button';
import { Field, FieldLabel } from '@/components/ui/field';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import { act, say, send } from '@/lib/act';
import { confirm } from '@/lib/dialogs';

interface Password {
    id: number;
    bank: string;
    text: string;
}

const props = defineProps<{ passwords: Password[]; keyMissing: boolean; banks: { id: string; name: string }[] }>();
const url = '/settings/passwords';
const bank = ref(props.banks[0]?.id ?? '');
const password = ref('');
const error = ref('');
const busy = ref(false);

async function add() {
    if (busy.value) return;
    if (!password.value) {
        error.value = 'Type the password';
        return;
    }
    busy.value = true;
    const { problem, text } = await send({ method: 'post', url, data: { bank: bank.value, password: password.value } });
    busy.value = false;
    error.value = problem ?? '';
    if (problem) return;
    password.value = '';
    say(text);
}

const clear = () =>
    confirm({ title: 'Clear every saved password?', text: 'You type each one again when a file needs it.', yes: 'Clear', onYes: () => act({ method: 'delete', url }) });
const remove = (p: Password) =>
    confirm({
        title: 'Remove this password?',
        text: `Locked files from ${p.bank} will ask for it again.`,
        yes: 'Remove',
        onYes: () => act({ method: 'delete', url: `${url}/${p.id}` }),
    });
</script>

<template>
    <PageHeader title="PDF passwords" back="/settings" />
    <Split>
        <template #aside>
            <Band v-if="keyMissing" label="Locked statements" mood="more">
                I lost the <span class="text-mood">key</span>.
                <template #below>The saved passwords cannot be read, because their key file is missing. Put it back and restart Dooit, or clear them.</template>
            </Band>
            <Band v-else label="Locked statements">
                Tell me once. I <span class="text-mood">open</span> them myself.
                <template #below>Each password is sealed with a key that is kept outside the database.</template>
            </Band>
        </template>
        <Button v-if="keyMissing" size="lg" class="w-full" @click="clear">Clear passwords</Button>
        <template v-else>
            <Rows v-if="passwords.length">
                <Row v-for="p in passwords" :key="p.id" :icon="Lock" :title="p.bank" :small="p.text">
                    <template #end>
                        <Button variant="ghost" size="icon-lg" class="-mr-2 rounded-full text-muted-foreground" :aria-label="`Remove password for ${p.bank}`" @click="remove(p)"
                            ><Trash2 aria-hidden="true"
                        /></Button>
                    </template>
                </Row>
            </Rows>
            <section>
                <h2 class="eyebrow mb-2.5 px-4">Add a password</h2>
                <form class="panel space-y-5 p-4 sm:p-5" novalidate @submit.prevent="add">
                    <Field>
                        <FieldLabel for="bank">Bank</FieldLabel>
                        <NativeSelect id="bank" v-model="bank" class="h-13 w-full rounded-2xl">
                            <NativeSelectOption v-for="b in banks" :key="b.id" :value="b.id">{{ b.name }}</NativeSelectOption>
                            <NativeSelectOption value="">Any bank</NativeSelectOption>
                        </NativeSelect>
                    </Field>
                    <PasswordField v-model="password" label="Password" :error="error" />
                    <Button type="submit" size="lg" class="w-full" :disabled="busy">Save password</Button>
                </form>
            </section>
        </template>
    </Split>
</template>
