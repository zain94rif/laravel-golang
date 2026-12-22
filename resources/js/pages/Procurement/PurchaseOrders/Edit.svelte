<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Purchase Orders" subtitle="Procurement / Purchase Orders">
    <PendingModule
        title="Edit Purchase Orders"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/procurement/purchase-orders"
        backLabel="Kembali ke Purchase Orders"
    />
</AppLayout>
