<script setup lang="ts">
import { reactive, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import PasswordField from '@/components/PasswordField.vue';
import { Button } from '@/components/ui/button';
import { useSave } from '@/lib/save';

const open = defineModel<boolean>('open', { required: true });
const id = useId();
const form = reactive({ current_password: '', password: '', password_confirmation: '' });
const { busy, errors, alert, save } = useSave((name) => name in form);
const change = () => save({ method: 'put', url: '/settings/password', data: { ...form } });
</script>

<template>
    <Modal v-model:open="open" title="Change password">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" class="space-y-5" novalidate @submit.prevent="change">
            <input type="text" name="username" autocomplete="username" value="owner" hidden readonly />
            <PasswordField v-model="form.current_password" label="Password now" name="current_password" autocomplete="current-password" :error="errors.current_password" />
            <PasswordField v-model="form.password" label="New password" name="password" autocomplete="new-password" :error="errors.password" />
            <PasswordField
                v-model="form.password_confirmation"
                label="New password, again"
                name="password_confirmation"
                autocomplete="new-password"
                :error="errors.password_confirmation"
            />
        </form>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="busy">Change password</Button>
        </template>
    </Modal>
</template>
