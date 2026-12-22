<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Tasks" subtitle="Projects / Tasks">
    <PendingModule
        title="Detail Tasks"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/projects/tasks"
        backLabel="Kembali ke Tasks"
    />
</AppLayout>
