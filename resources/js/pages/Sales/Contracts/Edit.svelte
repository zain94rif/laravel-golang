<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Edit Contracts" subtitle="Sales / Contracts">
    <PendingModule
        title="Edit Contracts"
        description="Form ubah belum tersedia karena endpoint update belum diimplementasikan di backend."
        detail={detail}
        backHref="/sales/contracts"
        backLabel="Kembali ke Contracts"
    />
</AppLayout>
