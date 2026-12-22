<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Leave Requests" subtitle="HCGA / Leave Requests">
    <PendingModule
        title="Tambah Leave Requests"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/hcga/leave-requests"
        backLabel="Kembali ke Leave Requests"
    />
</AppLayout>
