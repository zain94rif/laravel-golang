<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Roles" subtitle="Admin / Roles">
    <PendingModule
        title="Edit Roles"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/admin/roles"
        backLabel="Kembali ke Roles"
    />
</AppLayout>
