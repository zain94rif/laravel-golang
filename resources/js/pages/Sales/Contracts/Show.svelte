<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Contracts" subtitle="Sales / Contracts">
    <PendingModule
        title="Detail Contracts"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/sales/contracts"
        backLabel="Kembali ke Contracts"
    />
</AppLayout>
