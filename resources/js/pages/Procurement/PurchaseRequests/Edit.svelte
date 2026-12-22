<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Purchase Requests" subtitle="Procurement / Purchase Requests">
    <PendingModule
        title="Edit Purchase Requests"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/procurement/purchase-requests"
        backLabel="Kembali ke Purchase Requests"
    />
</AppLayout>
