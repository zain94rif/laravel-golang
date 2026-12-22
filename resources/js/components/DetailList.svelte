<script lang="ts">
    export let items: { label: string; value: unknown }[] = [];

    function display(value: unknown): string {
        if (value === null || value === undefined || value === '') return '—';
        if (typeof value === 'boolean') return value ? 'Ya' : 'Tidak';
        if (typeof value === 'number') return new Intl.NumberFormat('id-ID').format(value);
        return String(value);
    }
</script>

<dl class="divide-y divide-[#19140035] rounded-lg border border-[#19140035] bg-white px-6 dark:divide-[#3E3E3A] dark:border-[#3E3E3A] dark:bg-[#161615]">
    {#each items as item (item.label)}
        <div class="flex flex-wrap justify-between gap-4 py-3 text-sm">
            <dt class="text-[#706f6c] dark:text-[#A1A09A]">{item.label}</dt>
            <dd class="font-medium">{display(item.value)}</dd>
        </div>
    {/each}
</dl>
