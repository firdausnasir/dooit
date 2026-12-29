<script setup lang="ts">
// The password first, and then the device asks for a face, a finger or its code.
import { computed, ref, shallowRef, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import PasswordField from '@/components/PasswordField.vue';
import { Button } from '@/components/ui/button';
import { newPasskey, PasskeyProblem } from '@/lib/passkey';
import { useSave } from '@/lib/save';

const open = defineModel<boolean>('open', { required: true });
const id = useId();
const password = ref('');
const asking = ref(false);
const problem = shallowRef<PasskeyProblem | null>(null);
const { busy, alert: unsaved, save } = useSave();

const wrong = computed(() => (problem.value?.field === 'password' ? problem.value.message : undefined));
const alert = computed(() => (problem.value && !wrong.value ? { strong: 'Not added.', text: problem.value.message } : unsaved.value));

async function add() {
    if (asking.value || busy.value) return;
    asking.value = true;
    problem.value = null;
    try {
        const credential = await newPasskey(password.value);
        if (credential) await save({ method: 'post', url: '/settings/passkeys', data: { credential } });
    } catch (e) {
        problem.value = e instanceof PasskeyProblem ? e : new PasskeyProblem('Something went wrong.');
    } finally {
        asking.value = false;
    }
}
</script>

<template>
    <Modal v-model:open="open" title="Add a passkey">
        <Alert v-if="alert" v-bind="alert" />
        <p class="text-[15px] text-muted-foreground">Log in with your face, your finger or the code of this device.</p>
        <form :id="id" novalidate @submit.prevent="add">
            <input type="text" name="username" autocomplete="username" value="owner" hidden readonly />
            <PasswordField v-model="password" label="Password" name="password" autocomplete="current-password" :error="wrong" />
        </form>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="asking || busy">Add passkey</Button>
        </template>
    </Modal>
</template>
