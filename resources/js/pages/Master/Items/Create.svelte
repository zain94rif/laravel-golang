<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import CheckboxField from '../../../components/CheckboxField.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import TextField from '../../../components/TextField.svelte';

    const form = useForm({
        code: '',
        name: '',
        unit: '',
        is_active: true,
    });

    function submit() {
        form.post('/master/items');
    }
</script>

<AppLayout title="Tambah Item" subtitle="Master Data / Items">
    <FormCard
        title="Data item"
        description="Isi informasi dasar barang atau jasa."
        backHref="/master/items"
        submitLabel="Simpan Item"
        processing={form.processing}
        {submit}
    >
        <TextField label="Kode" bind:value={form.code} error={form.errors.code} required placeholder="ITM-003" />
        <TextField label="Nama" bind:value={form.name} error={form.errors.name} required />
        <TextField label="Satuan" bind:value={form.unit} error={form.errors.unit} placeholder="pcs, kg, jam" />
        <CheckboxField label="Aktif" bind:checked={form.is_active} description="Item aktif dapat dipakai transaksi." />
    </FormCard>
</AppLayout>
