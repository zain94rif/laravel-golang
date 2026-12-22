<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Journals" subtitle="Accfin / Journals">
    <PendingModule
        title="Detail Journals"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/accfin/journals"
        backLabel="Kembali ke Journals"
    />
</AppLayout>
