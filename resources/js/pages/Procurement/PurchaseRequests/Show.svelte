<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Purchase Requests" subtitle="Procurement / Purchase Requests">
    <PendingModule
        title="Detail Purchase Requests"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/procurement/purchase-requests"
        backLabel="Kembali ke Purchase Requests"
    />
</AppLayout>
