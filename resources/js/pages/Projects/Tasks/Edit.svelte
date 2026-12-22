<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Tasks" subtitle="Projects / Tasks">
    <PendingModule
        title="Edit Tasks"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/projects/tasks"
        backLabel="Kembali ke Tasks"
    />
</AppLayout>
