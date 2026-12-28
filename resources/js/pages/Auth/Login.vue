<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';
import { ArrowRight } from '@lucide/vue';
import PasswordField from '@/components/PasswordField.vue';
import { Switch } from '@/components/ui/switch';

// There is one account, so the form asks for the password only. It does not name the
// owner: a guest learns nothing about the account from this page.
const form = useForm({ password: '', remember: true });
const submit = () => form.post('/login', { onFinish: () => form.reset('password') });
</script>

<template>
    <Head title="Log in" />
    <form novalidate @submit.prevent="submit">
        <p class="eyebrow">Welcome back</p>
        <h1 tabindex="-1" class="mt-2 font-display text-4xl font-extrabold tracking-tight outline-none sm:text-5xl">Hi again.</h1>
        <p class="mt-3 text-[17px] leading-relaxed text-muted-foreground">Your password opens the months.</p>

        <div class="mt-8 space-y-4">
            <!-- A password manager files the password under this name. -->
            <input type="text" name="username" autocomplete="username" value="owner" hidden readonly />
            <PasswordField v-model="form.password" label="Password" name="password" autocomplete="current-password" :error="form.errors.password" />
            <label class="flex min-h-14 items-center justify-between gap-4 rounded-2xl bg-card px-4 ring-1 ring-border">
                <span>
                    <span class="block text-[15px] font-medium">Remember this device</span>
                    <span class="block text-[13px] text-muted-foreground">Stay logged in here</span>
                </span>
                <Switch v-model="form.remember" />
            </label>
        </div>

        <button
            type="submit"
            class="press mt-6 inline-flex h-13 w-full items-center justify-center gap-2 rounded-full bg-neon px-6 text-base font-semibold text-neon-foreground ring-1 ring-neon-edge outline-none ring-inset focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-60"
            :disabled="form.processing"
        >
            Open Dooit<ArrowRight class="size-5" aria-hidden="true" />
        </button>
        <p class="mt-5 text-[13px] leading-relaxed text-muted-foreground">
            Forgot it? Run <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-[12px] text-foreground">password:reset</code> on the server.
        </p>
    </form>
</template>
