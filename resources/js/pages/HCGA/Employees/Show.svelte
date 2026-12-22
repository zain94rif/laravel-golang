<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Employees" subtitle="HCGA / Employees">
    <PendingModule
        title="Detail Employees"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/hcga/employees"
        backLabel="Kembali ke Employees"
    />
</AppLayout>
