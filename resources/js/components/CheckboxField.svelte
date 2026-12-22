<script lang="ts">
    export let label: string;
    export let checked = false;
    export let description: string | undefined = undefined;
</script>

<label class="flex items-start gap-2 text-sm">
    <input type="checkbox" bind:checked class="mt-0.5" />
    <span>
        <span class="block font-medium">{label}</span>
        {#if description}
            <span class="mt-0.5 block text-xs text-[#706f6c] dark:text-[#A1A09A]">{description}</span>
        {/if}
    </span>
</label>
