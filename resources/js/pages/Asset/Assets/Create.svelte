<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Assets" subtitle="Asset / Assets">
    <PendingModule
        title="Tambah Assets"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/asset/assets"
        backLabel="Kembali ke Assets"
    />
</AppLayout>
