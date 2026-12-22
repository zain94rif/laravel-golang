<script lang="ts">
    import type { HTMLInputAttributes } from 'svelte/elements';

    export let label: string;
    export let value: string | number = '';
    export let error: string | undefined = undefined;
    export let type = 'text';
    export let required = false;
    export let autocomplete: HTMLInputAttributes['autocomplete'] = undefined;
    export let placeholder: string | undefined = undefined;
    export let hint: string | undefined = undefined;
</script>

<label class="block">
    <span class="mb-1 block text-sm font-medium">{label}</span>
    <input
        {type}
        {required}
        {placeholder}
        {autocomplete}
        bind:value
        class="w-full rounded-sm border border-[#19140035] bg-transparent px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:focus:border-[#EDEDEC]"
    />
    {#if error}
        <span class="mt-1 block text-sm text-[#d4351c] dark:text-[#ff7a6b]">{error}</span>
    {:else if hint}
        <span class="mt-1 block text-xs text-[#706f6c] dark:text-[#A1A09A]">{hint}</span>
    {/if}
</label>
