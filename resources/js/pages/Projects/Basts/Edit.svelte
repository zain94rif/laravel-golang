<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit BAST" subtitle="Projects / BAST">
    <PendingModule
        title="Edit BAST"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/projects/basts"
        backLabel="Kembali ke BAST"
    />
</AppLayout>
