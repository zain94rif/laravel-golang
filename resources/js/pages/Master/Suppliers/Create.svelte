<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import CheckboxField from '../../../components/CheckboxField.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import TextField from '../../../components/TextField.svelte';

    const form = useForm({
        code: '',
        name: '',
        email: '',
        phone: '',
        is_active: true,
    });

    function submit() {
        form.post('/master/suppliers');
    }
</script>

<AppLayout title="Tambah Supplier" subtitle="Master Data / Suppliers">
    <FormCard
        title="Data supplier"
        description="Isi informasi dasar pemasok."
        backHref="/master/suppliers"
        submitLabel="Simpan Supplier"
        processing={form.processing}
        {submit}
    >
        <TextField label="Kode" bind:value={form.code} error={form.errors.code} required placeholder="SUP-003" />
        <TextField label="Nama" bind:value={form.name} error={form.errors.name} required />
        <TextField label="Email" type="email" bind:value={form.email} error={form.errors.email} autocomplete="email" />
        <TextField label="Telepon" bind:value={form.phone} error={form.errors.phone} />
        <CheckboxField label="Aktif" bind:checked={form.is_active} description="Supplier aktif dapat dipakai pengadaan." />
    </FormCard>
</AppLayout>
