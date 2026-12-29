<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';
import { ArrowRight } from '@lucide/vue';
import PasswordField from '@/components/PasswordField.vue';
import { Button } from '@/components/ui/button';

// There is one account, so the form asks for the password only. It does not name the
// owner: a guest learns nothing about the account from this page. A device that logs in
// stays logged in, until he logs out or changes the password.
const form = useForm({ password: '', remember: true });
const submit = () => form.post('/login', { onFinish: () => form.reset('password') });
</script>

<template>
    <Head title="Log in" />
    <form novalidate @submit.prevent="submit">
        <h1 tabindex="-1" class="text-5xl font-extrabold outline-none">Hi <span class="text-muted-foreground">again.</span></h1>
        <div class="mt-8 space-y-6">
            <!-- A password manager files the password under this name. -->
            <input type="text" name="username" autocomplete="username" value="owner" hidden readonly />
            <PasswordField v-model="form.password" label="Password" name="password" autocomplete="current-password" :error="form.errors.password" />
            <Button type="submit" variant="neon" size="xl" class="w-full" :disabled="form.processing">Open Dooit<ArrowRight class="size-5" aria-hidden="true" /></Button>
            <p class="text-sm leading-relaxed text-muted-foreground">
                Forgot it? Only the computer that runs Dooit can set a new one, with
                <code class="rounded bg-muted px-1.5 py-0.5 font-sans font-semibold text-foreground">password:reset</code>
            </p>
        </div>
    </form>
</template>
