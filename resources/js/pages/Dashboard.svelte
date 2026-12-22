<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '../components/AppLayout.svelte';
    import type { AuthUser } from '../types';

    export let user: AuthUser;

    const shortcuts = [
        { label: 'Customers', href: '/master/customers', description: 'Data pelanggan' },
        { label: 'Items', href: '/master/items', description: 'Data barang dan jasa' },
        { label: 'Quotations', href: '/sales/quotations', description: 'Penawaran penjualan' },
        { label: 'Stock Movements', href: '/inventory/stock-movements', description: 'Pergerakan stok' },
        { label: 'Employees', href: '/hcga/employees', description: 'Data karyawan' },
        { label: 'Journals', href: '/accfin/journals', description: 'Jurnal akuntansi' },
    ];
</script>

<AppLayout title="Dashboard" subtitle="Ringkasan sistem ZaaS" {user}>
    <div class="space-y-8">
        <section class="rounded-lg border border-[#19140035] bg-white p-6 dark:border-[#3E3E3A] dark:bg-[#161615]">
            <p class="text-sm text-[#706f6c] dark:text-[#A1A09A]">Selamat datang</p>
            <p class="mt-2 text-xl font-medium">{user.name}</p>
            <p class="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">{user.email}</p>
        </section>

        <section>
            <div class="mb-4 flex items-center justify-between">
                <h2 class="text-lg font-medium">Akses cepat</h2>
                <Link href="/modules" class="text-sm underline">Lihat semua modul</Link>
            </div>

            <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {#each shortcuts as shortcut (shortcut.href)}
                    <Link
                        href={shortcut.href}
                        class="rounded-lg border border-[#19140035] bg-white p-5 transition-colors hover:border-[#1915014a] dark:border-[#3E3E3A] dark:bg-[#161615] dark:hover:border-[#62605b]"
                    >
                        <p class="font-medium">{shortcut.label}</p>
                        <p class="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">{shortcut.description}</p>
                    </Link>
                {/each}
            </div>
        </section>
    </div>
</AppLayout>
