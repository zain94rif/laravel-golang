<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail BAST" subtitle="Projects / BAST">
    <PendingModule
        title="Detail BAST"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/projects/basts"
        backLabel="Kembali ke BAST"
    />
</AppLayout>
