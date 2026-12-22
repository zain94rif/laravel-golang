<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Leave Requests" subtitle="HCGA / Leave Requests">
    <PendingModule
        title="Edit Leave Requests"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/hcga/leave-requests"
        backLabel="Kembali ke Leave Requests"
    />
</AppLayout>
