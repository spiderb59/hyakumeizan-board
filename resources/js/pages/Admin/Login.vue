<script setup lang="ts">
import { Head, useForm } from '@inertiajs/vue3';

defineProps<{
    title: string;
}>();

const form = useForm({
    email: '',
    password: '',
    remember: false,
});

function submit() {
    form.post('/admin/login');
}
</script>

<template>
    <Head :title="title" />
    <div class="flex min-h-screen items-center justify-center bg-paper px-4 text-ink">
        <main class="w-full max-w-sm rounded border border-sand bg-white p-6">
            <p class="font-mono text-xs tracking-widest text-vermillion uppercase">Admin</p>
            <h1 class="mt-1 font-serif text-2xl font-semibold text-pine">{{ title }}</h1>

            <form class="mt-5 space-y-4" @submit.prevent="submit">
                <div>
                    <label for="email" class="block text-xs font-medium text-ink/70">Email</label>
                    <input
                        id="email"
                        v-model="form.email"
                        type="email"
                        required
                        class="mt-1 w-full rounded border border-sand bg-paper px-3 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
                    />
                    <p v-if="form.errors.email" class="mt-1 text-xs text-vermillion">{{ form.errors.email }}</p>
                </div>

                <div>
                    <label for="password" class="block text-xs font-medium text-ink/70">Password</label>
                    <input
                        id="password"
                        v-model="form.password"
                        type="password"
                        required
                        class="mt-1 w-full rounded border border-sand bg-paper px-3 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
                    />
                    <p v-if="form.errors.password" class="mt-1 text-xs text-vermillion">{{ form.errors.password }}</p>
                </div>

                <label class="flex items-center gap-2 text-xs text-ink/80">
                    <input v-model="form.remember" type="checkbox" class="h-4 w-4 accent-pine" />
                    <span>Remember me</span>
                </label>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="w-full rounded bg-pine px-4 py-2 text-sm font-medium text-paper transition-colors hover:bg-deep disabled:opacity-60"
                >
                    Sign in
                </button>
            </form>
        </main>
    </div>
</template>
