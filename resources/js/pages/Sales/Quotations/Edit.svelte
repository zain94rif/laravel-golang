<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import SelectField from '../../../components/SelectField.svelte';
    import TextField from '../../../components/TextField.svelte';
    import type { Customer, Quotation } from '../../../types';

    export let item: Quotation;
    export let customers: Customer[] = [];

    const statusOptions = [
        { value: 'draft', label: 'Draft' },
        { value: 'sent', label: 'Dikirim' },
        { value: 'approved', label: 'Disetujui' },
        { value: 'rejected', label: 'Ditolak' },
    ];

    const customerOptions = customers.map((customer) => ({ value: customer.id, label: `${customer.code} — ${customer.name}` }));

    const form = useForm({
        number: item.number,
        customer_id: item.customer_id,
        status: item.status,
        total: item.total,
    });

    function submit() {
        form.put(`/sales/quotations/${item.id}`);
    }
</script>

<AppLayout title="Edit Quotation" subtitle={item.number}>
    <FormCard
        title="Ubah data quotation"
        backHref={`/sales/quotations/${item.id}`}
        submitLabel="Perbarui Quotation"
        processing={form.processing}
        {submit}
    >
        <TextField label="Nomor" bind:value={form.number} error={form.errors.number} required />
        <SelectField
            label="Customer"
            bind:value={form.customer_id}
            options={customerOptions}
            error={form.errors.customer_id}
            required
        />
        <SelectField label="Status" bind:value={form.status} options={statusOptions} error={form.errors.status} required />
        <TextField label="Total" type="number" bind:value={form.total} error={form.errors.total} />
    </FormCard>
</AppLayout>
