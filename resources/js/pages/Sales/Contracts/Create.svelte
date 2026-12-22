<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Contracts" subtitle="Sales / Contracts">
    <PendingModule
        title="Tambah Contracts"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/sales/contracts"
        backLabel="Kembali ke Contracts"
    />
</AppLayout>
