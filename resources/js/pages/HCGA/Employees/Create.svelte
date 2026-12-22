<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Tambah Employees" subtitle="HCGA / Employees">
    <PendingModule
        title="Tambah Employees"
        description="Form simpan belum tersedia karena endpoint store belum diimplementasikan di backend."
        backHref="/hcga/employees"
        backLabel="Kembali ke Employees"
    />
</AppLayout>
