<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import CheckboxField from '../../../components/CheckboxField.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import TextField from '../../../components/TextField.svelte';
    import type { Item } from '../../../types';

    export let item: Item;

    const form = useForm({
        code: item.code,
        name: item.name,
        unit: item.unit ?? '',
        is_active: item.is_active,
    });

    function submit() {
        form.put(`/master/items/${item.id}`);
    }
</script>

<AppLayout title="Edit Item" subtitle={item.name}>
    <FormCard
        title="Ubah data item"
        backHref={`/master/items/${item.id}`}
        submitLabel="Perbarui Item"
        processing={form.processing}
        {submit}
    >
        <TextField label="Kode" bind:value={form.code} error={form.errors.code} required />
        <TextField label="Nama" bind:value={form.name} error={form.errors.name} required />
        <TextField label="Satuan" bind:value={form.unit} error={form.errors.unit} placeholder="pcs, kg, jam" />
        <CheckboxField label="Aktif" bind:checked={form.is_active} />
    </FormCard>
</AppLayout>
