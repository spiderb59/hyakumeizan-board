<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';

import AdminLayout from '@/components/AdminLayout.vue';

interface DocEntry {
    category: string;
    path: string;
    title: string;
}

interface DocView {
    category: string;
    path: string;
    title: string;
    html: string;
}

const props = defineProps<{
    title: string;
    entries: DocEntry[];
    active_doc: DocView;
}>();

const grouped = computed(() => {
    const map = new Map<string, DocEntry[]>();
    for (const e of props.entries) {
        const list = map.get(e.category) ?? [];
        list.push(e);
        map.set(e.category, list);
    }
    return [...map.entries()];
});
</script>

<template>
    <Head :title="title" />
    <AdminLayout :title="title">
        <div class="grid gap-6 md:grid-cols-[240px_1fr]">
            <aside class="space-y-4 rounded border border-sand bg-white p-4">
                <div v-for="[cat, items] in grouped" :key="cat">
                    <h2 class="font-mono text-xs font-medium tracking-wider text-vermillion uppercase">{{ cat }}</h2>
                    <ul class="mt-1.5 space-y-1">
                        <li v-for="doc in items" :key="doc.path">
                            <Link
                                :href="`/admin/docs?doc=${encodeURIComponent(doc.path)}`"
                                class="block rounded px-2 py-1 text-xs transition-colors"
                                :class="
                                    doc.path === active_doc.path
                                        ? 'bg-pine font-medium text-paper'
                                        : 'text-ink/80 hover:bg-paper hover:text-pine'
                                "
                            >
                                {{ doc.title }}
                            </Link>
                        </li>
                    </ul>
                </div>
            </aside>

            <article class="rounded border border-sand bg-white p-6">
                <div class="mb-4 border-b border-sand pb-3 font-mono text-xs text-ink/60">
                    {{ active_doc.category }} · {{ active_doc.path }}
                </div>
                <!-- Server-rendered HTML from embedded repository docs/ -->
                <div v-html="active_doc.html" />
            </article>
        </div>
    </AdminLayout>
</template>
