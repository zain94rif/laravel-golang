<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Contracts" subtitle="Sales / Contracts">
    <PendingModule
        title="Contracts"
        description="Daftar data masih kosong karena backend belum menghubungkan query untuk modul ini."
        backHref="/modules"
        backLabel="Lihat modul"
    />
</AppLayout>
