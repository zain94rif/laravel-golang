<script lang="ts">
    export let value: string | boolean | null | undefined = undefined;

    $: label = typeof value === 'boolean' ? (value ? 'Aktif' : 'Nonaktif') : value || '—';
    $: positive =
        value === true ||
        (typeof value === 'string' && ['active', 'approved', 'posted', 'completed', 'draft', 'open'].includes(value.toLowerCase()));
</script>

<span
    class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium {positive
        ? 'bg-[#e6f4e7] text-[#256029] dark:bg-[#1c3a20] dark:text-[#a7d8aa]'
        : 'bg-[#f2f2f1] text-[#706f6c] dark:bg-[#2b2b29] dark:text-[#A1A09A]'}"
>
    {label}
</span>
