<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Purchase Orders" subtitle="Procurement / Purchase Orders">
    <PendingModule
        title="Detail Purchase Orders"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/procurement/purchase-orders"
        backLabel="Kembali ke Purchase Orders"
    />
</AppLayout>
