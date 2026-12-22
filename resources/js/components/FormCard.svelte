<script lang="ts">
    import { Link } from '@inertiajs/svelte';

    export let title: string;
    export let description: string | undefined = undefined;
    export let backHref: string;
    export let submitLabel = 'Simpan';
    export let processing = false;
    export let submit: () => void;
</script>

<div class="max-w-2xl rounded-lg border border-[#19140035] bg-white p-6 dark:border-[#3E3E3A] dark:bg-[#161615]">
    <h2 class="text-lg font-medium">{title}</h2>
    {#if description}
        <p class="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">{description}</p>
    {/if}

    <form class="mt-6 space-y-5" on:submit|preventDefault={submit}>
        <slot />

        <div class="flex items-center gap-3 border-t border-[#19140035] pt-5 dark:border-[#3E3E3A]">
            <button
                type="submit"
                disabled={processing}
                class="rounded-sm border border-black bg-[#1b1b18] px-5 py-2 text-sm font-medium text-white hover:bg-black disabled:opacity-60 dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A] dark:hover:bg-white"
            >
                {processing ? 'Menyimpan...' : submitLabel}
            </button>
            <Link href={backHref} class="rounded-sm px-3 py-2 text-sm text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-[#EDEDEC]">
                Batal
            </Link>
        </div>
    </form>
</div>
