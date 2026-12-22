<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Tasks" subtitle="Projects / Tasks">
    <PendingModule
        title="Tambah Tasks"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/projects/tasks"
        backLabel="Kembali ke Tasks"
    />
</AppLayout>
