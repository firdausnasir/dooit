<script setup lang="ts">
import { Lock } from '@lucide/vue';
import { ref } from 'vue';
import PasswordField from '@/components/PasswordField.vue';
import Row from '@/components/Row.vue';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { confirmUnused, skip, unlock } from '@/lib/files';
import type { Chosen } from '@/lib/files';
import { Ask } from '@/lib/icons';

const props = defineProps<{ file: Chosen }>();
const password = ref('');
const remember = ref(true);
const busy = ref(false);
const error = ref('');

async function open() {
    if (busy.value) return;
    if (!password.value) {
        error.value = 'Type the password';
        return;
    }
    busy.value = true;
    const opened = await unlock(props.file, password.value, remember.value);
    busy.value = false;
    error.value = opened ? '' : 'That password did not open it';
}

async function notUsed() {
    busy.value = true;
    await confirmUnused(props.file);
    busy.value = false;
}
</script>

<template>
    <Row v-if="file.status === 'locked'" :icon="Lock" look :title="file.name" small="It needs a password">
        <template #below>
            <form class="space-y-4 px-4 pb-4" novalidate @submit.prevent="open">
                <PasswordField v-model="password" label="PDF password" :error="error" />
                <Label class="text-base font-normal"><Checkbox v-model="remember" class="size-5" />Remember it</Label>
                <Button type="submit" size="lg" class="w-full" :disabled="busy">Open</Button>
            </form>
        </template>
    </Row>
    <Row v-else :icon="Ask" look title="Was this card not used?" :small="file.text">
        <template #below>
            <div class="flex gap-3 px-4 pb-4 *:flex-1">
                <Button variant="secondary" size="lg" :disabled="busy" @click="skip(file)">Skip file</Button>
                <Button size="lg" :disabled="busy" @click="notUsed">Not used</Button>
            </div>
        </template>
    </Row>
</template>
