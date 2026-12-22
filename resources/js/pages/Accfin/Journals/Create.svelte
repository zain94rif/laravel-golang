<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Journals" subtitle="Accfin / Journals">
    <PendingModule
        title="Tambah Journals"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/accfin/journals"
        backLabel="Kembali ke Journals"
    />
</AppLayout>
