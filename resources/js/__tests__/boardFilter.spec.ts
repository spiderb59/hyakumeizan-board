import { describe, expect, it } from 'vitest';

import { filterAndSortMountains, type BoardFiltersState, type MountainDTO } from '../lib/boardFilter';

const sample: MountainDTO[] = [
    {
        id: 38,
        name_en: 'Mount Fuji',
        name_ja: '富士山',
        reading: 'ふじさん',
        elevation_m: 3776,
        prefecture: 'Shizuoka / Yamanashi',
        range: 'Independent',
        region: 'Chubu',
        season_status: 'closed_winter',
        weekend_score: { score: 20, badge: 'closed_winter', reasons: ['closed for winter season'] },
        latest_snapshot: {
            fetched_at: '2026-12-05T00:00:00Z',
            temp_c: -14,
            apparent_temp_c: -24,
            wind_speed_ms: 21,
            wind_gust_ms: 30,
            precip_mm: 0,
            snow_depth_cm: 45,
            freezing_level_m: 1400,
            weather_code: 71,
        },
    },
    {
        id: 90,
        name_en: 'Odaigahara',
        name_ja: '大台ヶ原山',
        reading: 'おおだいがはらやま',
        elevation_m: 1695,
        prefecture: 'Nara / Mie',
        range: 'Kii Mountains',
        region: 'Kansai',
        season_status: 'in_season',
        weekend_score: { score: 86, badge: 'good', reasons: [] },
        latest_snapshot: {
            fetched_at: '2026-12-05T00:00:00Z',
            temp_c: 6,
            apparent_temp_c: 4,
            wind_speed_ms: 5,
            wind_gust_ms: 8,
            precip_mm: 0,
            snow_depth_cm: 0,
            freezing_level_m: 2400,
            weather_code: 1,
        },
    },
];

const defaultFilters: BoardFiltersState = {
    search: '',
    region: '',
    status: '',
    badge: '',
    snowOnly: false,
    sortBy: 'id',
};

describe('filterAndSortMountains', () => {
    it('filters by Japanese or English name', () => {
        expect(filterAndSortMountains(sample, { ...defaultFilters, search: '富士' })).toHaveLength(1);
        expect(filterAndSortMountains(sample, { ...defaultFilters, search: 'odaigahara' })).toHaveLength(1);
    });

    it('filters by region, badge, and snow-only', () => {
        expect(filterAndSortMountains(sample, { ...defaultFilters, region: 'Kansai' })).toHaveLength(1);
        expect(filterAndSortMountains(sample, { ...defaultFilters, badge: 'good' })).toHaveLength(1);
        expect(filterAndSortMountains(sample, { ...defaultFilters, snowOnly: true })).toHaveLength(1);
    });

    it('sorts by elevation descending and score descending', () => {
        const byElev = filterAndSortMountains(sample, { ...defaultFilters, sortBy: 'elevation_desc' });
        expect(byElev[0].name_en).toBe('Mount Fuji');

        const byScore = filterAndSortMountains(sample, { ...defaultFilters, sortBy: 'score_desc' });
        expect(byScore[0].name_en).toBe('Odaigahara');
    });
});
