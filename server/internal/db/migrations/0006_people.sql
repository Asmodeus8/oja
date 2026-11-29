create table employees (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  user_id uuid references users(id) on delete set null,
  first_name text not null,
  last_name text not null default '',
  email text not null default '',
  phone text not null default '',
  job_title text not null default '',
  department text not null default '',
  employment_type text not null default 'full_time' check (employment_type in ('full_time','part_time','contract','intern')),
  status text not null default 'active' check (status in ('active','exited')),
  manager_id uuid references employees(id) on delete set null,
  start_date date not null,
  monthly_salary bigint not null default 0 check (monthly_salary >= 0),
  annual_leave_days int not null default 20 check (annual_leave_days between 0 and 365),
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  unique (org_id, user_id)
);
create index employees_org_idx on employees(org_id, status, first_name);

create table leave_requests (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  employee_id uuid not null references employees(id) on delete cascade,
  type text not null check (type in ('annual','sick','unpaid','maternity','paternity','other')),
  start_date date not null,
  end_date date not null,
  days int not null check (days > 0),
  reason text not null default '',
  status text not null default 'pending' check (status in ('pending','approved','rejected','cancelled')),
  decided_by uuid references users(id) on delete set null,
  decided_at timestamptz,
  created_at timestamptz not null default now(),
  check (end_date >= start_date)
);
create index leave_requests_org_idx on leave_requests(org_id, status, start_date);
create index leave_requests_employee_idx on leave_requests(employee_id, start_date);

create table attendance (
  id uuid primary key default gen_random_uuid(),
  org_id uuid not null references orgs(id) on delete cascade,
  employee_id uuid not null references employees(id) on delete cascade,
  date date not null,
  check_in timestamptz not null,
  check_out timestamptz,
  unique (employee_id, date),
  check (check_out is null or check_out >= check_in)
);
create index attendance_org_date_idx on attendance(org_id, date);
