<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
    export let id: string | number;

    const detail = `id: ${id}`;
</script>

<AppLayout title="Detail Roles" subtitle="Admin / Roles">
    <PendingModule
        title="Detail Roles"
        description="Detail record belum tersedia karena endpoint show belum mengembalikan data."
        detail={detail}
        backHref="/admin/roles"
        backLabel="Kembali ke Roles"
    />
</AppLayout>
