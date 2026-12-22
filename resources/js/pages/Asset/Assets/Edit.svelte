<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Assets" subtitle="Asset / Assets">
    <PendingModule
        title="Edit Assets"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/asset/assets"
        backLabel="Kembali ke Assets"
    />
</AppLayout>
