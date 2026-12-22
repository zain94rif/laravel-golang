<script lang="ts">
    import { Link, router } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DataTable from '../../../components/DataTable.svelte';
    import type { CanProps, Supplier } from '../../../types';

    export let items: Supplier[] = [];
    export let can: CanProps = {};

    const columns = [
        { key: 'code', label: 'Kode' },
        { key: 'name', label: 'Nama' },
        { key: 'email', label: 'Email' },
        { key: 'phone', label: 'Telepon' },
        { key: 'is_active', label: 'Status' },
    ];

    function destroy(item: Supplier) {
        if (!window.confirm(`Hapus supplier ${item.name}?`)) return;
        router.delete(`/master/suppliers/${item.id}`);
    }
</script>

<AppLayout title="Suppliers" subtitle="Kelola data pemasok">
    <svelte:fragment slot="actions">
        {#if can.manage}
            <Link
                href="/master/suppliers/create"
                class="rounded-sm border border-black bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
            >
                Tambah Supplier
            </Link>
        {/if}
    </svelte:fragment>

    <DataTable {columns} rows={items} emptyMessage="Belum ada supplier. Tambahkan supplier pertama.">
        <svelte:fragment slot="row-actions" let:row>
            <Link href={`/master/suppliers/${row.id}`} class="text-sm underline">Detail</Link>
            {#if can.manage}
                <Link href={`/master/suppliers/${row.id}/edit`} class="text-sm underline">Edit</Link>
                <button type="button" on:click={() => destroy(row)} class="text-sm text-[#d4351c] hover:underline">Hapus</button>
            {/if}
        </svelte:fragment>
    </DataTable>
</AppLayout>
