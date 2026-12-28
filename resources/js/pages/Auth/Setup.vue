<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';
import { ArrowRight } from '@lucide/vue';
import PasswordField from '@/components/PasswordField.vue';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

// Shown once, on the first run. Whoever fills it in owns the app.
const form = useForm({ name: '', password: '', password_confirmation: '' });
const submit = () => form.post('/setup', { onFinish: () => form.reset('password', 'password_confirmation') });
</script>

<template>
    <Head title="Set up" />
    <form novalidate @submit.prevent="submit">
        <p class="eyebrow">First run</p>
        <h1 tabindex="-1" class="mt-2 font-display text-5xl font-extrabold tracking-tight outline-none sm:text-6xl">Make it <span class="voice font-normal">yours.</span></h1>
        <p class="mt-3 text-[17px] leading-relaxed text-muted-foreground">This makes the one account that can open the app.</p>

        <div class="mt-8 space-y-4">
            <Field :data-invalid="!!form.errors.name || undefined">
                <FieldLabel for="name">Your name</FieldLabel>
                <Input
                    id="name"
                    v-model="form.name"
                    name="name"
                    autocomplete="name"
                    class="h-13 rounded-2xl bg-card dark:bg-card"
                    :aria-invalid="!!form.errors.name"
                    :aria-describedby="form.errors.name ? 'name-error' : undefined"
                />
                <FieldError v-if="form.errors.name" id="name-error">{{ form.errors.name }}</FieldError>
            </Field>
            <PasswordField v-model="form.password" label="Password" name="password" autocomplete="new-password" :error="form.errors.password" />
            <PasswordField v-model="form.password_confirmation" label="Password again" name="password_confirmation" autocomplete="new-password" />
        </div>

        <button
            type="submit"
            class="press mt-6 inline-flex h-14 w-full items-center justify-center gap-2 rounded-full bg-neon px-6 text-base font-semibold text-neon-foreground ring-1 ring-neon-edge outline-none ring-inset focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-60"
            :disabled="form.processing"
        >
            Start<ArrowRight class="size-5" aria-hidden="true" />
        </button>
        <p class="mt-5 text-[13px] leading-relaxed text-muted-foreground">At least 8 characters. There is no email to send a new one to, so keep it somewhere safe.</p>
    </form>
</template>
