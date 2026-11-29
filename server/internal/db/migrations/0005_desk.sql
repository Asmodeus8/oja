create table sla_policies (
  org_id uuid not null references orgs(id) on delete cascade,
  priority text not null check (priority in ('low','medium','high','urgent')),
  first_response_hours int not null check (first_response_hours > 0),
  resolution_hours int not null check (resolution_hours > 0),
  primary key (org_id, priority)
);

create table tickets (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  number text not null,
  subject text not null,
  status text not null default 'open' check (status in ('open','pending','resolved','closed')),
  priority text not null default 'medium' check (priority in ('low','medium','high','urgent')),
  channel text not null default 'email' check (channel in ('email','phone','web','whatsapp','walk_in')),
  company_id uuid references companies(id) on delete set null,
  contact_id uuid references contacts(id) on delete set null,
  assignee_id uuid references users(id) on delete set null,
  first_response_due timestamptz not null,
  resolution_due timestamptz not null,
  first_responded_at timestamptz,
  resolved_at timestamptz,
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (org_id, number)
);
create index tickets_org_idx on tickets(org_id, status, created_at desc);
create index tickets_assignee_idx on tickets(org_id, assignee_id, status);

create table ticket_messages (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  ticket_id uuid not null references tickets(id) on delete cascade,
  kind text not null check (kind in ('customer','reply','note')),
  user_id uuid references users(id) on delete set null,
  body text not null,
  created_at timestamptz not null default now()
);
create index ticket_messages_ticket_idx on ticket_messages(ticket_id, created_at);
