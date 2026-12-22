<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Roles" subtitle="Admin / Roles">
    <PendingModule
        title="Tambah Roles"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/admin/roles"
        backLabel="Kembali ke Roles"
    />
</AppLayout>
