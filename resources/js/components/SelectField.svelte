<script lang="ts">
    export let label: string;
    export let value: string | number = '';
    export let options: { value: string | number; label: string }[] = [];
    export let error: string | undefined = undefined;
    export let required = false;
    export let placeholder = 'Pilih...';
</script>

<label class="block">
    <span class="mb-1 block text-sm font-medium">{label}</span>
    <select
        {required}
        bind:value
        class="w-full rounded-sm border border-[#19140035] bg-transparent px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:focus:border-[#EDEDEC]"
    >
        <option value="">{placeholder}</option>
        {#each options as option (option.value)}
            <option value={option.value}>{option.label}</option>
        {/each}
    </select>
    {#if error}
        <span class="mt-1 block text-sm text-[#d4351c] dark:text-[#ff7a6b]">{error}</span>
    {/if}
</label>
