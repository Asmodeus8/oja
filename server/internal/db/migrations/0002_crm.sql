create table companies (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  name text not null,
  industry text not null default '',
  website text not null default '',
  email text not null default '',
  phone text not null default '',
  address text not null default '',
  owner_id uuid references users(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index companies_org_idx on companies(org_id, name);

create table contacts (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  company_id uuid references companies(id) on delete set null,
  first_name text not null,
  last_name text not null default '',
  email text not null default '',
  phone text not null default '',
  title text not null default '',
  owner_id uuid references users(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index contacts_org_idx on contacts(org_id, first_name, last_name);
create index contacts_company_idx on contacts(company_id);

create table pipeline_stages (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  name text not null,
  position int not null,
  probability int not null default 0 check (probability between 0 and 100),
  kind text not null default 'open' check (kind in ('open','won','lost'))
);
create index pipeline_stages_org_idx on pipeline_stages(org_id, position);

create table deals (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  title text not null,
  amount bigint not null default 0 check (amount >= 0),
  stage_id uuid not null references pipeline_stages(id),
  company_id uuid references companies(id) on delete set null,
  contact_id uuid references contacts(id) on delete set null,
  owner_id uuid references users(id) on delete set null,
  expected_close date,
  closed_at timestamptz,
  position double precision not null default 0,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index deals_org_stage_idx on deals(org_id, stage_id, position);

create table activities (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  kind text not null check (kind in ('call','meeting','task','note')),
  subject text not null,
  body text not null default '',
  due_at timestamptz,
  done_at timestamptz,
  deal_id uuid references deals(id) on delete cascade,
  contact_id uuid references contacts(id) on delete cascade,
  company_id uuid references companies(id) on delete cascade,
  owner_id uuid references users(id) on delete set null,
  created_at timestamptz not null default now()
);
create index activities_org_due_idx on activities(org_id, done_at, due_at);
create index activities_deal_idx on activities(deal_id);
