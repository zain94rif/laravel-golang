<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Assets" subtitle="Asset / Assets">
    <PendingModule
        title="Detail Assets"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/asset/assets"
        backLabel="Kembali ke Assets"
    />
</AppLayout>
