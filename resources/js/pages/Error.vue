<script setup lang="ts">
defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <div class="flex min-h-screen items-center justify-center bg-paper px-6 text-ink">
        <main class="flex items-center gap-4 text-ink/70">
            <span class="border-r border-sand pr-4 font-mono text-lg font-medium text-pine">
                {{ error.status }}
            </span>
            <p class="text-sm">{{ error.message }}</p>
        </main>
    </div>
</template>
