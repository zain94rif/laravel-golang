<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Leave Requests" subtitle="HCGA / Leave Requests">
    <PendingModule
        title="Detail Leave Requests"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/hcga/leave-requests"
        backLabel="Kembali ke Leave Requests"
    />
</AppLayout>
