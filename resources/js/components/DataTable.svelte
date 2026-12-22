<script context="module" lang="ts">
    export type Column = {
        key: string;
        label: string;
        align?: 'left' | 'right';
    };
</script>

<script lang="ts">
    export let columns: Column[];
    export let rows: any[] = [];
    export let emptyMessage = 'Belum ada data.';

    function display(row: any, key: string): string {
        const value = key.split('.').reduce<unknown>((current, part) => {
            if (current === null || current === undefined || typeof current !== 'object') return undefined;
            return (current as Record<string, unknown>)[part];
        }, row);

        if (value === null || value === undefined || value === '') return '—';
        if (typeof value === 'boolean') return value ? 'Ya' : 'Tidak';
        if (typeof value === 'number') return new Intl.NumberFormat('id-ID').format(value);
        return String(value);
    }
</script>

{#if rows.length === 0}
    <div class="rounded-lg border border-dashed border-[#19140035] bg-white px-6 py-12 text-center dark:border-[#3E3E3A] dark:bg-[#161615]">
        <p class="text-sm text-[#706f6c] dark:text-[#A1A09A]">{emptyMessage}</p>
    </div>
{:else}
    <div class="overflow-hidden rounded-lg border border-[#19140035] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
        <div class="overflow-x-auto">
            <table class="w-full text-left text-sm">
                <thead class="border-b border-[#19140035] bg-[#fafaf9] text-xs uppercase tracking-wide text-[#706f6c] dark:border-[#3E3E3A] dark:bg-[#1d1d1b] dark:text-[#A1A09A]">
                    <tr>
                        {#each columns as column (column.key)}
                            <th class="px-4 py-3 font-medium {column.align === 'right' ? 'text-right' : 'text-left'}">
                                {column.label}
                            </th>
                        {/each}
                        {#if $$slots['row-actions']}
                            <th class="px-4 py-3 text-right font-medium">Aksi</th>
                        {/if}
                    </tr>
                </thead>
                <tbody class="divide-y divide-[#19140035] dark:divide-[#3E3E3A]">
                    {#each rows as row (row.id)}
                        <tr class="hover:bg-[#fafaf9] dark:hover:bg-[#1d1d1b]">
                            {#each columns as column (column.key)}
                                <td class="px-4 py-3 {column.align === 'right' ? 'text-right' : 'text-left'}">
                                    {display(row, column.key)}
                                </td>
                            {/each}
                            {#if $$slots['row-actions']}
                                <td class="px-4 py-3 text-right">
                                    <div class="inline-flex items-center gap-3">
                                        <slot name="row-actions" {row} />
                                    </div>
                                </td>
                            {/if}
                        </tr>
                    {/each}
                </tbody>
            </table>
        </div>
    </div>
{/if}
