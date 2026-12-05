<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3';

import AdminLayout from '@/components/AdminLayout.vue';

interface MountainOption {
    id: number;
    name_en: string;
    name_ja: string;
}

interface ClimbRow {
    id: number;
    mountain_id: number;
    climbed_at: string;
    spot_guide_url: string;
    video_url: string;
    notes: string;
    mountain?: MountainOption;
}

defineProps<{
    title: string;
    climbs: ClimbRow[];
    mountains: MountainOption[];
}>();

const form = useForm({
    mountain_id: '' as number | '',
    climbed_at: '',
    spot_guide_url: '',
    video_url: '',
    notes: '',
});

function submit() {
    form.post('/admin/climbs', {
        onSuccess: () => form.reset(),
    });
}

function removeClimb(id: number) {
    router.delete(`/admin/climbs/${id}`);
}
</script>

<template>
    <Head :title="title" />
    <AdminLayout :title="title">
        <div class="grid gap-6 lg:grid-cols-[320px_1fr]">
            <form class="space-y-3 rounded border border-sand bg-white p-4" @submit.prevent="submit">
                <h2 class="font-serif text-lg font-semibold text-pine">Log Climb</h2>

                <div>
                    <label for="mountain_id" class="block text-xs font-medium text-ink/70">Mountain</label>
                    <select
                        id="mountain_id"
                        v-model="form.mountain_id"
                        required
                        class="mt-1 w-full rounded border border-sand bg-paper px-2.5 py-1.5 text-sm"
                    >
                        <option value="" disabled>Select peak...</option>
                        <option v-for="m in mountains" :key="m.id" :value="m.id">
                            #{{ m.id }} {{ m.name_en }} ({{ m.name_ja }})
                        </option>
                    </select>
                </div>

                <div>
                    <label for="climbed_at" class="block text-xs font-medium text-ink/70">Date</label>
                    <input
                        id="climbed_at"
                        v-model="form.climbed_at"
                        type="date"
                        required
                        class="mt-1 w-full rounded border border-sand bg-paper px-2.5 py-1.5 font-mono text-sm"
                    />
                </div>

                <div>
                    <label for="spot_guide_url" class="block text-xs font-medium text-ink/70">Spot Guide URL</label>
                    <input
                        id="spot_guide_url"
                        v-model="form.spot_guide_url"
                        type="url"
                        placeholder="https://travel-transit.com/..."
                        class="mt-1 w-full rounded border border-sand bg-paper px-2.5 py-1.5 text-sm"
                    />
                </div>

                <div>
                    <label for="video_url" class="block text-xs font-medium text-ink/70">Video URL</label>
                    <input
                        id="video_url"
                        v-model="form.video_url"
                        type="url"
                        placeholder="https://youtube.com/..."
                        class="mt-1 w-full rounded border border-sand bg-paper px-2.5 py-1.5 text-sm"
                    />
                </div>

                <div>
                    <label for="notes" class="block text-xs font-medium text-ink/70">Notes</label>
                    <textarea
                        id="notes"
                        v-model="form.notes"
                        rows="2"
                        class="mt-1 w-full rounded border border-sand bg-paper px-2.5 py-1.5 text-sm"
                    />
                </div>

                <button
                    type="submit"
                    :disabled="form.processing"
                    class="w-full rounded bg-pine px-4 py-2 text-sm font-medium text-paper hover:bg-deep disabled:opacity-60"
                >
                    Save climb
                </button>
            </form>

            <div class="overflow-x-auto rounded border border-sand bg-white">
                <table class="w-full text-left text-sm">
                    <thead
                        class="border-b border-sand bg-paper text-xs font-medium tracking-wider text-ink/70 uppercase"
                    >
                        <tr>
                            <th class="px-3.5 py-2.5">Peak</th>
                            <th class="px-3.5 py-2.5">Date</th>
                            <th class="px-3.5 py-2.5">Notes</th>
                            <th class="px-3.5 py-2.5 text-right">Action</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-sand/70">
                        <tr v-for="c in climbs" :key="c.id">
                            <td class="px-3.5 py-2.5 font-medium text-ink">
                                {{ c.mountain?.name_en ?? `#${c.mountain_id}` }}
                            </td>
                            <td class="px-3.5 py-2.5 font-mono text-xs">{{ c.climbed_at.slice(0, 10) }}</td>
                            <td class="px-3.5 py-2.5 text-xs text-ink/75">{{ c.notes || '—' }}</td>
                            <td class="px-3.5 py-2.5 text-right">
                                <button
                                    type="button"
                                    class="rounded border border-vermillion/40 px-2.5 py-1 text-xs text-vermillion hover:bg-vermillion/10"
                                    @click="removeClimb(c.id)"
                                >
                                    Delete
                                </button>
                            </td>
                        </tr>
                        <tr v-if="climbs.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-sm text-ink/60">No climbs logged yet.</td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </AdminLayout>
</template>
