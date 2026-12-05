<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { ref } from 'vue';

import AdminLayout from '@/components/AdminLayout.vue';

interface RegionStatus {
    region: string;
    mountain_count: number;
    snapshot_count: number;
    last_fetched_at: string;
    stale: boolean;
}

defineProps<{
    title: string;
    regions: RegionStatus[];
}>();

const refreshing = ref(false);

function triggerRefresh() {
    refreshing.value = true;
    router.post(
        '/admin/ingestion/refresh',
        {},
        {
            onFinish: () => {
                refreshing.value = false;
            },
        },
    );
}
</script>

<template>
    <Head :title="title" />
    <AdminLayout :title="title">
        <div class="mb-4 flex items-center justify-between">
            <p class="text-sm text-ink/70">
                Open-Meteo <span class="font-mono">jma_seamless</span> region batches (3h cadence).
            </p>
            <button
                type="button"
                :disabled="refreshing"
                class="rounded bg-pine px-4 py-2 text-sm font-medium text-paper hover:bg-deep disabled:opacity-60"
                @click="triggerRefresh"
            >
                Refresh now
            </button>
        </div>

        <div class="overflow-x-auto rounded border border-sand bg-white">
            <table class="w-full text-left text-sm">
                <thead class="border-b border-sand bg-paper text-xs font-medium tracking-wider text-ink/70 uppercase">
                    <tr>
                        <th class="px-4 py-2.5">Region</th>
                        <th class="px-4 py-2.5 text-right">Peaks</th>
                        <th class="px-4 py-2.5 text-right">Snapshots</th>
                        <th class="px-4 py-2.5">Last Fetched</th>
                        <th class="px-4 py-2.5 text-right">Status</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-sand/70">
                    <tr v-for="r in regions" :key="r.region">
                        <td class="px-4 py-2.5 font-medium text-ink">{{ r.region }}</td>
                        <td class="px-4 py-2.5 text-right font-mono text-xs">{{ r.mountain_count }}</td>
                        <td class="px-4 py-2.5 text-right font-mono text-xs">{{ r.snapshot_count }}</td>
                        <td class="px-4 py-2.5 font-mono text-xs text-ink/70">{{ r.last_fetched_at || 'Never' }}</td>
                        <td class="px-4 py-2.5 text-right">
                            <span
                                class="rounded border px-2 py-0.5 font-mono text-xs"
                                :class="
                                    r.stale
                                        ? 'border-vermillion/40 bg-vermillion/10 text-vermillion'
                                        : 'border-pine/30 bg-pine/10 text-pine'
                                "
                            >
                                {{ r.stale ? 'Stale' : 'Fresh' }}
                            </span>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </AdminLayout>
</template>
