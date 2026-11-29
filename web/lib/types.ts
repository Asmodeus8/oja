export type Role = "owner" | "admin" | "member";

export type Me = { user: { id: string; email: string; name: string }; orgs: { id: string; name: string; role: Role }[] };

export type Org = {
  id: string;
  name: string;
  currency: string;
  vat_rate_bp: number;
  address: string;
  email: string;
  phone: string;
  role: Role;
};

export type Member = { user_id: string; name: string; email: string; role: Role; joined_at: string };

export type Company = {
  id: string;
  name: string;
  industry: string;
  website: string;
  email: string;
  phone: string;
  address: string;
  owner_id: string | null;
  owner_name: string | null;
  contacts: number;
  open_deals: number;
  created_at: string;
};

export type Contact = {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  title: string;
  company_id: string | null;
  company_name: string | null;
  owner_id: string | null;
  owner_name: string | null;
  created_at: string;
};

export type Stage = { id: string; name: string; position: number; probability: number; kind: "open" | "won" | "lost" };

export type Deal = {
  id: string;
  title: string;
  amount: number;
  stage_id: string;
  stage_name: string;
  stage_kind: "open" | "won" | "lost";
  probability: number;
  company_id: string | null;
  company_name: string | null;
  contact_id: string | null;
  contact_name: string | null;
  owner_id: string | null;
  owner_name: string | null;
  expected_close: string | null;
  closed_at: string | null;
  position: number;
  open_activities: number;
  created_at: string;
};

export type Activity = {
  id: string;
  kind: "call" | "meeting" | "task" | "note";
  subject: string;
  body: string;
  due_at: string | null;
  done_at: string | null;
  deal_id: string | null;
  deal_title: string | null;
  contact_id: string | null;
  contact_name: string | null;
  company_id: string | null;
  company_name: string | null;
  owner_id: string | null;
  owner_name: string | null;
  created_at: string;
};

export type CrmSummary = {
  open_deals: number;
  open_value: number;
  weighted_value: number;
  won_this_month: number;
  won_value_this_month: number;
  activities_due_today: number;
  activities_overdue: number;
  companies: number;
  contacts: number;
  by_stage: { stage_id: string; name: string; kind: string; count: number; value: number }[];
};

export type Item = { id: string; name: string; description: string; unit_price: number; taxable: boolean; archived: boolean };

export type DocLine = { id?: string; item_id: string | null; description: string; quantity: number; unit_price: number; taxable: boolean; amount?: number };

export type Payment = {
  id: string;
  amount: number;
  date: string;
  method: string;
  reference: string;
  deposit_account_id: string;
  deposit_account_name: string;
};

export type Doc = {
  id: string;
  kind: "quote" | "invoice";
  number: string;
  status: string;
  overdue: boolean;
  company_id: string;
  company_name: string;
  contact_id: string | null;
  contact_name: string | null;
  deal_id: string | null;
  quote_id: string | null;
  issue_date: string;
  due_date: string | null;
  notes: string;
  subtotal: number;
  tax: number;
  total: number;
  amount_paid: number;
  balance: number;
  created_at: string;
  lines?: DocLine[];
  payments?: Payment[];
};

export type Account = { id: string; code: string; name: string; type: string; system_key: string | null; balance: number };

export type Expense = {
  id: string;
  date: string;
  vendor: string;
  description: string;
  amount: number;
  expense_account_id: string;
  expense_account_name: string;
  paid_from_account_id: string;
  paid_from_account_name: string;
};

export type BooksSummary = {
  invoiced_this_month: number;
  collected_this_month: number;
  expenses_this_month: number;
  receivables: number;
  overdue: number;
  overdue_count: number;
  cash_and_bank: number;
  open_quotes: number;
  open_quotes_value: number;
  months: { month: string; income: number; expenses: number }[];
};

export type ReportLine = { code: string; name: string; amount: number };

export type Project = {
  id: string;
  name: string;
  description: string;
  status: "active" | "on_hold" | "completed" | "archived";
  company_id: string | null;
  company_name: string | null;
  deal_id: string | null;
  owner_id: string | null;
  owner_name: string | null;
  start_date: string | null;
  due_date: string | null;
  budget: number;
  tasks_total: number;
  tasks_done: number;
  tasks_overdue: number;
  minutes_logged: number;
};

export type TaskStatus = "todo" | "in_progress" | "review" | "done";
export type Priority = "low" | "medium" | "high" | "urgent";

export type Task = {
  id: string;
  project_id: string;
  project_name: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: Priority;
  assignee_id: string | null;
  assignee_name: string | null;
  due_date: string | null;
  position: number;
  completed_at: string | null;
  comments: number;
  minutes_logged: number;
};

export type Comment = { id: string; user_id: string | null; user_name: string | null; body: string; created_at: string };

export type TimeEntry = {
  id: string;
  project_id: string;
  task_id: string | null;
  task_title: string | null;
  user_id: string | null;
  user_name: string | null;
  date: string;
  minutes: number;
  note: string;
  billable: boolean;
};

export type Ticket = {
  id: string;
  number: string;
  subject: string;
  status: "open" | "pending" | "resolved" | "closed";
  priority: Priority;
  channel: string;
  company_id: string | null;
  company_name: string | null;
  contact_id: string | null;
  contact_name: string | null;
  contact_email: string | null;
  assignee_id: string | null;
  assignee_name: string | null;
  first_response_due: string;
  resolution_due: string;
  first_responded_at: string | null;
  resolved_at: string | null;
  first_response_breached: boolean;
  resolution_breached: boolean;
  messages: number;
  last_activity_at: string;
  created_at: string;
  thread?: { id: string; kind: "customer" | "reply" | "note"; user_name: string | null; body: string; created_at: string }[];
};

export type Employee = {
  id: string;
  user_id: string | null;
  first_name: string;
  last_name: string;
  email: string;
  phone: string;
  job_title: string;
  department: string;
  employment_type: string;
  status: string;
  manager_id: string | null;
  manager_name: string | null;
  start_date: string;
  monthly_salary: number | null;
  annual_leave_days: number;
  on_leave_today: boolean;
};

export type Leave = {
  id: string;
  employee_id: string;
  employee_name: string;
  department: string;
  type: string;
  start_date: string;
  end_date: string;
  days: number;
  reason: string;
  status: "pending" | "approved" | "rejected" | "cancelled";
  decided_by_name: string | null;
  created_at: string;
};

export type AuditEvent = { id: number; user_name: string | null; action: string; entity: string; entity_id: string | null; summary: string; created_at: string };
