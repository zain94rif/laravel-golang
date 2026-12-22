<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Purchase Requests" subtitle="Procurement / Purchase Requests">
    <PendingModule
        title="Tambah Purchase Requests"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/procurement/purchase-requests"
        backLabel="Kembali ke Purchase Requests"
    />
</AppLayout>
