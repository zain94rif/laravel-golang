<script lang="ts">
    import AppLayout from '../../../components/AppLayout.svelte';
    import PendingModule from '../../../components/PendingModule.svelte';
</script>

<AppLayout title="Reports" subtitle="Admin / Reports">
    <PendingModule
        title="Reports"
        description="Daftar data masih kosong karena backend belum menghubungkan query untuk modul ini."
        backHref="/modules"
        backLabel="Lihat modul"
    />
</AppLayout>
