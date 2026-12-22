<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DataTable from '../../../components/DataTable.svelte';
    import type { CanProps, StockMovement } from '../../../types';

    export let items: StockMovement[] = [];
    export let can: CanProps = {};

    const columns = [
        { key: 'number', label: 'Nomor' },
        { key: 'item.name', label: 'Item' },
        { key: 'warehouse', label: 'Gudang' },
        { key: 'movement', label: 'Jenis' },
        { key: 'quantity', label: 'Kuantitas', align: 'right' as const },
        { key: 'reference', label: 'Referensi' },
    ];
</script>

<AppLayout title="Stock Movements" subtitle="Pergerakan stok gudang">
    <svelte:fragment slot="actions">
        {#if can.manage}
            <Link
                href="/inventory/stock-movements/create"
                class="rounded-sm border border-black bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
            >
                Tambah Pergerakan
            </Link>
        {/if}
    </svelte:fragment>

    <DataTable {columns} rows={items} emptyMessage="Belum ada pergerakan stok.">
        <svelte:fragment slot="row-actions" let:row>
            <Link href={`/inventory/stock-movements/${row.id}`} class="text-sm underline">Detail</Link>
        </svelte:fragment>
    </DataTable>
</AppLayout>
