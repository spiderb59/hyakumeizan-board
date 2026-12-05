<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';

defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <Head :title="`${error.status} — Hyaku-meizan Board`" />

    <div class="flex min-h-screen items-center justify-center bg-paper px-6 text-ink">
        <main class="w-full max-w-md border border-sand bg-paper p-8">
            <div class="mb-4 flex items-baseline gap-3 border-b border-sand pb-4">
                <span class="font-mono text-2xl font-medium text-vermillion">
                    {{ error.status }}
                </span>
                <h1 class="font-display text-xl font-medium text-ink">
                    {{ error.status === 404 ? 'Trailhead not found' : 'Something went wrong' }}
                </h1>
            </div>

            <p class="mb-6 text-sm leading-relaxed text-ink/75">
                {{ error.message }}
            </p>

            <Link
                href="/"
                class="inline-flex items-center border border-pine bg-pine px-4 py-2 text-xs font-medium uppercase tracking-wider text-paper transition-colors hover:bg-deep"
            >
                Back to Board
            </Link>
        </main>
    </div>
</template>
