<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let key: string;

    const detail = `key: ${key}`;
</script>

<AppLayout title="Detail Reports" subtitle="Admin / Reports">
    <PendingModule
        title="Detail Reports"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/admin/reports"
        backLabel="Kembali ke Reports"
    />
</AppLayout>
