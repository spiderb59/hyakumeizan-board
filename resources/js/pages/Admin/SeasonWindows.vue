<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { computed, reactive, ref } from 'vue';

import AdminLayout from '@/components/AdminLayout.vue';

interface SeasonWindow {
    id: number;
    typical_start: string;
    typical_end: string;
    winter_closed: boolean;
    restricted: boolean;
    restriction_note: string;
    official_url: string;
}

interface MountainWithSeason {
    id: number;
    name_en: string;
    name_ja: string;
    region: string;
    season_window?: SeasonWindow;
}

const props = defineProps<{
    title: string;
    mountains: MountainWithSeason[];
}>();

const search = ref('');
const editingID = ref<number | null>(null);
const draft = reactive({
    typical_start: '',
    typical_end: '',
    winter_closed: false,
    restricted: false,
    restriction_note: '',
    official_url: '',
});

const filtered = computed(() => {
    const q = search.value.trim().toLowerCase();
    if (!q) return props.mountains;
    return props.mountains.filter(
        (m) => m.name_en.toLowerCase().includes(q) || m.name_ja.includes(q) || m.region.toLowerCase().includes(q),
    );
});

function startEdit(w: SeasonWindow) {
    editingID.value = w.id;
    draft.typical_start = w.typical_start;
    draft.typical_end = w.typical_end;
    draft.winter_closed = w.winter_closed;
    draft.restricted = w.restricted;
    draft.restriction_note = w.restriction_note;
    draft.official_url = w.official_url;
}

function saveEdit(id: number) {
    router.patch(
        `/admin/season-windows/${id}`,
        { ...draft },
        {
            preserveScroll: true,
            onSuccess: () => {
                editingID.value = null;
            },
        },
    );
}
</script>

<template>
    <Head :title="title" />
    <AdminLayout :title="title">
        <div class="mb-4 flex items-center justify-between gap-3">
            <input
                v-model="search"
                type="search"
                placeholder="Filter by peak or region..."
                class="w-full max-w-xs rounded border border-sand bg-white px-3 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
            />
            <span class="font-mono text-xs text-ink/60">{{ filtered.length }} / {{ mountains.length }}</span>
        </div>

        <div class="overflow-x-auto rounded border border-sand bg-white">
            <table class="w-full text-left text-sm">
                <thead class="border-b border-sand bg-paper text-xs font-medium tracking-wider text-ink/70 uppercase">
                    <tr>
                        <th class="px-3 py-2.5 font-mono">#</th>
                        <th class="px-3 py-2.5">Peak</th>
                        <th class="px-3 py-2.5">Window</th>
                        <th class="px-3 py-2.5">Flags</th>
                        <th class="px-3 py-2.5">Note</th>
                        <th class="px-3 py-2.5 text-right">Action</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-sand/70">
                    <tr v-for="m in filtered" :key="m.id">
                        <td class="px-3 py-2.5 font-mono text-xs text-ink/50">{{ m.id }}</td>
                        <td class="px-3 py-2.5">
                            <div class="font-medium text-ink">{{ m.name_en }}</div>
                            <div class="text-xs text-ink/60">{{ m.name_ja }} · {{ m.region }}</div>
                        </td>
                        <template v-if="m.season_window && editingID === m.season_window.id">
                            <td class="px-3 py-2.5">
                                <div class="flex items-center gap-1">
                                    <input
                                        v-model="draft.typical_start"
                                        class="w-16 rounded border border-sand px-1.5 py-1 font-mono text-xs"
                                    />
                                    <span>–</span>
                                    <input
                                        v-model="draft.typical_end"
                                        class="w-16 rounded border border-sand px-1.5 py-1 font-mono text-xs"
                                    />
                                </div>
                            </td>
                            <td class="px-3 py-2.5 text-xs">
                                <label class="mr-3 inline-flex items-center gap-1">
                                    <input v-model="draft.winter_closed" type="checkbox" class="accent-pine" /> Winter
                                </label>
                                <label class="inline-flex items-center gap-1">
                                    <input v-model="draft.restricted" type="checkbox" class="accent-vermillion" />
                                    Restricted
                                </label>
                            </td>
                            <td class="px-3 py-2.5">
                                <input
                                    v-model="draft.restriction_note"
                                    placeholder="Restriction note"
                                    class="w-full rounded border border-sand px-2 py-1 text-xs"
                                />
                            </td>
                            <td class="px-3 py-2.5 text-right whitespace-nowrap">
                                <button
                                    type="button"
                                    class="mr-2 rounded bg-pine px-2.5 py-1 text-xs font-medium text-paper"
                                    @click="saveEdit(m.season_window.id)"
                                >
                                    Save
                                </button>
                                <button
                                    type="button"
                                    class="rounded border border-sand px-2.5 py-1 text-xs text-ink/70"
                                    @click="editingID = null"
                                >
                                    Cancel
                                </button>
                            </td>
                        </template>
                        <template v-else-if="m.season_window">
                            <td class="px-3 py-2.5 font-mono text-xs">
                                {{ m.season_window.typical_start }} – {{ m.season_window.typical_end }}
                            </td>
                            <td class="px-3 py-2.5 text-xs">
                                <span v-if="m.season_window.restricted" class="font-medium text-vermillion">
                                    Restricted
                                </span>
                                <span v-else-if="m.season_window.winter_closed" class="text-ink/70">Winter-closed</span>
                                <span v-else class="text-pine">Year-round</span>
                            </td>
                            <td class="px-3 py-2.5 text-xs text-ink/70">
                                {{ m.season_window.restriction_note || '—' }}
                            </td>
                            <td class="px-3 py-2.5 text-right">
                                <button
                                    type="button"
                                    class="rounded border border-sand px-2.5 py-1 text-xs font-medium text-pine hover:bg-paper"
                                    @click="startEdit(m.season_window)"
                                >
                                    Edit
                                </button>
                            </td>
                        </template>
                    </tr>
                </tbody>
            </table>
        </div>
    </AdminLayout>
</template>
