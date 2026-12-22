<script lang="ts">
    import { Link } from '@inertiajs/svelte';

    export let title: string;
    export let description: string;
    export let detail: string | undefined = undefined;
    export let backHref: string;
    export let backLabel = 'Kembali';
</script>

<div class="max-w-2xl rounded-lg border border-dashed border-[#19140035] bg-white p-8 dark:border-[#3E3E3A] dark:bg-[#161615]">
    <h2 class="text-lg font-medium">{title}</h2>
    <p class="mt-2 text-sm text-[#706f6c] dark:text-[#A1A09A]">{description}</p>
    {#if detail}
        <p class="mt-3 rounded-sm bg-[#fafaf9] px-3 py-2 text-xs text-[#706f6c] dark:bg-[#1d1d1b] dark:text-[#A1A09A]">
            {detail}
        </p>
    {/if}
    <Link href={backHref} class="mt-6 inline-block text-sm underline">{backLabel}</Link>
</div>
