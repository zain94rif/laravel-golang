<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Purchase Orders" subtitle="Procurement / Purchase Orders">
    <PendingModule
        title="Tambah Purchase Orders"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/procurement/purchase-orders"
        backLabel="Kembali ke Purchase Orders"
    />
</AppLayout>
