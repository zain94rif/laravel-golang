<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '../../components/AppLayout.svelte';
    import type { ModuleCard } from '../../types';

    export let modules: ModuleCard[] = [];

    const entrypoints: Record<string, string> = {
        master: '/master/customers',
        sales: '/sales/quotations',
        procurement: '/procurement/purchase-requests',
        inventory: '/inventory/stock-movements',
        asset: '/asset/assets',
        hcga: '/hcga/employees',
        accfin: '/accfin/journals',
        projects: '/projects/tasks',
        admin: '/admin/roles',
    };
</script>

<AppLayout title="Modul" subtitle="Daftar modul yang tersedia di ZaaS">
    <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {#each modules as module (module.key)}
            <div class="flex flex-col rounded-lg border border-[#19140035] bg-white p-5 dark:border-[#3E3E3A] dark:bg-[#161615]">
                <div class="flex items-center justify-between gap-3">
                    <h2 class="text-lg font-medium">{module.name}</h2>
                    <span class="rounded-full bg-[#f2f2f1] px-2 py-0.5 text-xs text-[#706f6c] dark:bg-[#2b2b29] dark:text-[#A1A09A]">
                        {module.status}
                    </span>
                </div>
                <p class="mt-2 flex-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">{module.description}</p>
                {#if entrypoints[module.key]}
                    <Link href={entrypoints[module.key]} class="mt-5 text-sm underline">Buka modul</Link>
                {/if}
            </div>
        {/each}
    </div>
</AppLayout>
