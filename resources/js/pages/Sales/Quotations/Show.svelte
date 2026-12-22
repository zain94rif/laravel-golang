<script lang="ts">
    import { Link, router } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DetailList from '../../../components/DetailList.svelte';
    import type { CanProps, Quotation } from '../../../types';

    export let item: Quotation;
    export let can: CanProps = {};

    const details = [
        { label: 'ID', value: item.id },
        { label: 'Nomor', value: item.number },
        { label: 'Customer', value: item.customer?.name ?? `#${item.customer_id}` },
        { label: 'Status', value: item.status },
        { label: 'Total', value: item.total },
        { label: 'Tanggal terbit', value: item.issued_at },
        { label: 'Dibuat', value: item.created_at },
        { label: 'Diperbarui', value: item.updated_at },
    ];

    function destroy() {
        if (!window.confirm(`Hapus quotation ${item.number}?`)) return;
        router.delete(`/sales/quotations/${item.id}`);
    }
</script>

<AppLayout title={item.number} subtitle={`Quotation · ${item.customer?.name ?? 'Customer'}`}>
    <svelte:fragment slot="actions">
        <Link href="/sales/quotations" class="rounded-sm border border-[#19140035] px-4 py-2 text-sm dark:border-[#3E3E3A]">
            Kembali
        </Link>
        {#if can.manage}
            <Link
                href={`/sales/quotations/${item.id}/edit`}
                class="rounded-sm border border-black bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
            >
                Edit
            </Link>
        {/if}
    </svelte:fragment>

    <div class="max-w-2xl space-y-4">
        <DetailList items={details} />
        {#if can.manage}
            <button type="button" on:click={destroy} class="text-sm text-[#d4351c] hover:underline">Hapus quotation</button>
        {/if}
    </div>
</AppLayout>
