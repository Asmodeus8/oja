create table ledger_accounts (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  code text not null,
  name text not null,
  type text not null check (type in ('asset','liability','equity','income','expense')),
  system_key text,
  created_at timestamptz not null default now(),
  unique (org_id, code),
  unique (org_id, system_key)
);

create table journal_entries (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  date date not null,
  memo text not null,
  source text not null,
  source_id uuid,
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now()
);
create index journal_entries_org_idx on journal_entries(org_id, date desc, created_at desc);
create index journal_entries_source_idx on journal_entries(source_id);

create table journal_lines (
  id bigserial primary key,
  entry_id uuid not null references journal_entries(id) on delete cascade,
  account_id uuid not null references ledger_accounts(id),
  debit bigint not null default 0,
  credit bigint not null default 0,
  check (debit >= 0 and credit >= 0 and (debit = 0 or credit = 0) and debit + credit > 0)
);
create index journal_lines_entry_idx on journal_lines(entry_id);
create index journal_lines_account_idx on journal_lines(account_id);

create table items (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  name text not null,
  description text not null default '',
  unit_price bigint not null default 0 check (unit_price >= 0),
  taxable boolean not null default true,
  archived boolean not null default false,
  created_at timestamptz not null default now()
);
create index items_org_idx on items(org_id, name);

create table documents (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  kind text not null check (kind in ('quote','invoice')),
  number text not null,
  status text not null,
  company_id uuid not null references companies(id),
  contact_id uuid references contacts(id) on delete set null,
  deal_id uuid references deals(id) on delete set null,
  quote_id uuid references documents(id) on delete set null,
  issue_date date not null,
  due_date date,
  notes text not null default '',
  subtotal bigint not null default 0,
  tax bigint not null default 0,
  total bigint not null default 0,
  amount_paid bigint not null default 0,
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (org_id, kind, number)
);
create index documents_org_idx on documents(org_id, kind, issue_date desc);
create index documents_company_idx on documents(company_id);

create table document_lines (
  id uuid primary key default gen_random_uuid(),
  document_id uuid not null references documents(id) on delete cascade,
  item_id uuid references items(id) on delete set null,
  description text not null,
  quantity_x100 bigint not null check (quantity_x100 > 0),
  unit_price bigint not null check (unit_price >= 0),
  taxable boolean not null,
  amount bigint not null,
  position int not null
);
create index document_lines_doc_idx on document_lines(document_id, position);

create table payments (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  document_id uuid not null references documents(id),
  amount bigint not null check (amount > 0),
  date date not null,
  method text not null check (method in ('bank_transfer','cash','card','pos','other')),
  reference text not null default '',
  deposit_account_id uuid not null references ledger_accounts(id),
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now()
);
create index payments_doc_idx on payments(document_id);

create table expenses (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  date date not null,
  vendor text not null,
  description text not null default '',
  amount bigint not null check (amount > 0),
  expense_account_id uuid not null references ledger_accounts(id),
  paid_from_account_id uuid not null references ledger_accounts(id),
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now()
);
create index expenses_org_idx on expenses(org_id, date desc);
