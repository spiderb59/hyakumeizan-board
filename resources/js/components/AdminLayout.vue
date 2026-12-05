<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

defineProps<{
    title: string;
}>();

const page = usePage();
const status = computed(() => (page.props.status as string | undefined) ?? '');

const navItems = [
    { href: '/admin/season-windows', label: 'Season Windows' },
    { href: '/admin/climbs', label: 'Climbs' },
    { href: '/admin/ingestion', label: 'Ingestion' },
    { href: '/admin/docs', label: 'Docs' },
];

function logout() {
    router.post('/admin/logout');
}
</script>

<template>
    <div class="min-h-screen bg-paper text-ink">
        <header class="border-b border-sand bg-white">
            <div class="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-3.5 sm:px-6">
                <div class="flex items-center gap-6">
                    <Link href="/" class="font-serif text-lg font-semibold text-pine hover:text-vermillion">
                        Hyaku-meizan Board
                    </Link>
                    <nav aria-label="Admin navigation" class="flex flex-wrap items-center gap-1">
                        <Link
                            v-for="item in navItems"
                            :key="item.href"
                            :href="item.href"
                            class="rounded px-2.5 py-1 text-sm transition-colors"
                            :class="
                                page.url.startsWith(item.href)
                                    ? 'bg-pine text-paper'
                                    : 'text-ink/80 hover:bg-paper hover:text-pine'
                            "
                        >
                            {{ item.label }}
                        </Link>
                    </nav>
                </div>

                <button
                    type="button"
                    class="rounded border border-sand px-3 py-1 text-xs font-medium text-ink/80 hover:border-vermillion hover:text-vermillion"
                    @click="logout"
                >
                    Sign out
                </button>
            </div>
        </header>

        <main class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
            <div
                v-if="status"
                role="status"
                class="mb-6 rounded border border-moss/40 bg-moss/15 px-3.5 py-2 text-sm text-pine"
            >
                {{ status }}
            </div>

            <h1 class="mb-6 font-serif text-2xl font-semibold text-pine">{{ title }}</h1>
            <slot />
        </main>
    </div>
</template>
