export interface Ticket {
  id: number;
  ticket_number: string;
  user_id: number;
  category_id: number;
  subject: string;
  description: string;
  priority: 'low' | 'medium' | 'high' | 'critical';
  status: 'open' | 'in_progress' | 'resolved' | 'closed';
  sla_deadline: string;
  created_at: string;
}