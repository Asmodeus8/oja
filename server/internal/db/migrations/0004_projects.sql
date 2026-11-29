create table projects (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  name text not null,
  description text not null default '',
  status text not null default 'active' check (status in ('active','on_hold','completed','archived')),
  company_id uuid references companies(id) on delete set null,
  deal_id uuid references deals(id) on delete set null,
  owner_id uuid references users(id) on delete set null,
  start_date date,
  due_date date,
  budget bigint not null default 0 check (budget >= 0),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index projects_org_idx on projects(org_id, status, created_at desc);

create table tasks (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  project_id uuid not null references projects(id) on delete cascade,
  title text not null,
  description text not null default '',
  status text not null default 'todo' check (status in ('todo','in_progress','review','done')),
  priority text not null default 'medium' check (priority in ('low','medium','high','urgent')),
  assignee_id uuid references users(id) on delete set null,
  due_date date,
  position double precision not null default 0,
  completed_at timestamptz,
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now()
);
create index tasks_project_idx on tasks(project_id, status, position);
create index tasks_assignee_idx on tasks(org_id, assignee_id, status);

create table task_comments (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  task_id uuid not null references tasks(id) on delete cascade,
  user_id uuid references users(id) on delete set null,
  body text not null,
  created_at timestamptz not null default now()
);
create index task_comments_task_idx on task_comments(task_id, created_at);

create table time_entries (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  project_id uuid not null references projects(id) on delete cascade,
  task_id uuid references tasks(id) on delete set null,
  user_id uuid references users(id) on delete set null,
  date date not null,
  minutes int not null check (minutes > 0 and minutes <= 1440),
  note text not null default '',
  billable boolean not null default true,
  created_at timestamptz not null default now()
);
create index time_entries_project_idx on time_entries(project_id, date desc);
