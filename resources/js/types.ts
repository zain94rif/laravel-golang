export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export interface CanProps {
    manage?: boolean;
}

export interface Timestamped {
    id: number;
    created_at: string;
    updated_at: string;
}

export interface Customer extends Timestamped {
    code: string;
    name: string;
    email: string | null;
    phone: string | null;
    is_active: boolean;
}

export interface Supplier extends Timestamped {
    code: string;
    name: string;
    email: string | null;
    phone: string | null;
    is_active: boolean;
}

export interface Item extends Timestamped {
    code: string;
    name: string;
    unit: string | null;
    is_active: boolean;
}

export interface Quotation extends Timestamped {
    number: string;
    customer_id: number;
    status: string;
    total: number;
    issued_at: string | null;
    customer?: Customer | null;
}

export interface StockMovement extends Timestamped {
    number: string;
    item_id: number;
    warehouse: string;
    movement: string;
    quantity: number;
    reference: string | null;
    posted_at: string | null;
    item?: Item | null;
}

export interface NavItem {
    label: string;
    href: string;
}

export interface NavGroup {
    label: string;
    items: NavItem[];
}

export interface ModuleCard {
    key: string;
    name: string;
    status: string;
    description: string;
}
