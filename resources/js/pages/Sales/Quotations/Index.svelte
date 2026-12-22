<script lang="ts">
    import { Link, router } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DataTable from '../../../components/DataTable.svelte';
    import type { CanProps, Quotation } from '../../../types';

    export let items: Quotation[] = [];
    export let can: CanProps = {};

    const columns = [
        { key: 'number', label: 'Nomor' },
        { key: 'customer.name', label: 'Customer' },
        { key: 'status', label: 'Status' },
        { key: 'total', label: 'Total', align: 'right' as const },
        { key: 'issued_at', label: 'Tanggal' },
    ];

    function destroy(item: Quotation) {
        if (!window.confirm(`Hapus quotation ${item.number}?`)) return;
        router.delete(`/sales/quotations/${item.id}`);
    }
</script>

<AppLayout title="Quotations" subtitle="Kelola penawaran penjualan">
    <svelte:fragment slot="actions">
        {#if can.manage}
            <Link
                href="/sales/quotations/create"
                class="rounded-sm border border-black bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
            >
                Tambah Quotation
            </Link>
        {/if}
    </svelte:fragment>

    <DataTable {columns} rows={items} emptyMessage="Belum ada quotation. Tambahkan quotation pertama.">
        <svelte:fragment slot="row-actions" let:row>
            <Link href={`/sales/quotations/${row.id}`} class="text-sm underline">Detail</Link>
            {#if can.manage}
                <Link href={`/sales/quotations/${row.id}/edit`} class="text-sm underline">Edit</Link>
                <button type="button" on:click={() => destroy(row)} class="text-sm text-[#d4351c] hover:underline">Hapus</button>
            {/if}
        </svelte:fragment>
    </DataTable>
</AppLayout>
