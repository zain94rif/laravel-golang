<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DetailList from '../../../components/DetailList.svelte';
    import type { StockMovement } from '../../../types';

    export let item: StockMovement;

    const details = [
        { label: 'ID', value: item.id },
        { label: 'Nomor', value: item.number },
        { label: 'Item', value: item.item?.name ?? `#${item.item_id}` },
        { label: 'Gudang', value: item.warehouse },
        { label: 'Jenis', value: item.movement },
        { label: 'Kuantitas', value: item.quantity },
        { label: 'Referensi', value: item.reference },
        { label: 'Tanggal posting', value: item.posted_at },
        { label: 'Dibuat', value: item.created_at },
        { label: 'Diperbarui', value: item.updated_at },
    ];
</script>

<AppLayout title={item.number} subtitle="Inventory / Stock Movements">
    <svelte:fragment slot="actions">
        <Link href="/inventory/stock-movements" class="rounded-sm border border-[#19140035] px-4 py-2 text-sm dark:border-[#3E3E3A]">
            Kembali
        </Link>
    </svelte:fragment>

    <div class="max-w-2xl">
        <DetailList items={details} />
    </div>
</AppLayout>
