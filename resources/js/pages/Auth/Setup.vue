<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';
import { ArrowRight } from '@lucide/vue';
import PasswordField from '@/components/PasswordField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';

// Shown once, on the first run. Whoever fills it in owns the app.
const form = useForm({ name: '', password: '', password_confirmation: '' });
const submit = () => form.post('/setup', { onFinish: () => form.reset('password', 'password_confirmation') });
</script>

<template>
    <Head title="Set up" />
    <form novalidate @submit.prevent="submit">
        <h1 tabindex="-1" class="text-5xl font-extrabold outline-none">Make it <span class="text-muted-foreground">yours.</span></h1>
        <p class="mt-3 text-[17px] leading-relaxed text-muted-foreground">This makes the one account that can open Dooit.</p>
        <div class="mt-8 space-y-6">
            <TextField v-model="form.name" label="Your name" :error="form.errors.name" />
            <PasswordField v-model="form.password" label="Password" name="password" autocomplete="new-password" :error="form.errors.password" />
            <PasswordField v-model="form.password_confirmation" label="Password, again" name="password_confirmation" autocomplete="new-password" />
            <Button type="submit" variant="neon" size="xl" class="w-full" :disabled="form.processing">Start<ArrowRight class="size-5" aria-hidden="true" /></Button>
            <p class="text-sm leading-relaxed text-muted-foreground">At least 8 characters. There is no email to send a new one to, so keep it somewhere safe.</p>
        </div>
    </form>
</template>
