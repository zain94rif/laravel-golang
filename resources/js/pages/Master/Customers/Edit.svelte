<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import CheckboxField from '../../../components/CheckboxField.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import TextField from '../../../components/TextField.svelte';
    import type { Customer } from '../../../types';

    export let item: Customer;

    const form = useForm({
        code: item.code,
        name: item.name,
        email: item.email ?? '',
        phone: item.phone ?? '',
        is_active: item.is_active,
    });

    function submit() {
        form.put(`/master/customers/${item.id}`);
    }
</script>

<AppLayout title="Edit Customer" subtitle={item.name}>
    <FormCard
        title="Ubah data customer"
        backHref={`/master/customers/${item.id}`}
        submitLabel="Perbarui Customer"
        processing={form.processing}
        {submit}
    >
        <TextField label="Kode" bind:value={form.code} error={form.errors.code} required />
        <TextField label="Nama" bind:value={form.name} error={form.errors.name} required />
        <TextField label="Email" type="email" bind:value={form.email} error={form.errors.email} autocomplete="email" />
        <TextField label="Telepon" bind:value={form.phone} error={form.errors.phone} />
        <CheckboxField label="Aktif" bind:checked={form.is_active} />
    </FormCard>
</AppLayout>
