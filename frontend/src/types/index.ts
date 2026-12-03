export type UserRole = 'admin' | 'coordinator' | 'substitute' | 'common_user';

export type EventStatus =
  | 'draft'
  | 'pending_approval'
  | 'approved'
  | 'rejected'
  | 'correction_requested'
  | 'cancelled';

export type ReservationStatus =
  | 'confirmed'
  | 'pending_approval'
  | 'rejected'
  | 'cancelled';

export type WaitlistStatus =
  | 'waiting'
  | 'notified'
  | 'accepted'
  | 'expired'
  | 'cancelled';

export interface Parish {
  id: string;
  name: string;
  pastor_name: string;
  address: string;
  city: string;
  state: string;
  zip_code: string;
  phone?: string;
  email?: string;
  description?: string;
  website?: string;
  instagram?: string;
  facebook?: string;
  latitude?: number;
  longitude?: number;
  google_maps_url?: string;
  main_photo_url?: string;
  is_active: boolean;
}

export interface Community {
  id: string;
  parish_id: string;
  name: string;
  patron_saint: string;
  address: string;
  phone?: string;
  email?: string;
  description?: string;
  instagram?: string;
  facebook?: string;
  latitude?: number;
  longitude?: number;
  google_maps_url?: string;
  main_photo_url?: string;
  status: 'active' | 'inactive';
}

export interface Person {
  id: string;
  full_name: string;
  birth_date?: string;
  gender?: string;
  profile_photo_url?: string;
  status: 'active' | 'inactive';
  created_at: string;
  updated_at: string;
}

export interface User {
  id: string;
  email: string;
  name: string;
  person_id?: string;
  google_id?: string;
  avatar_url?: string;
  role: UserRole;
  status: 'active' | 'inactive';
  last_login_at?: string;
}

export interface Pastoral {
  id: string;
  name: string;
  description?: string;
  coordinator_person_id?: string;
  substitute_person_id?: string;
  coordinator_name?: string;
  substitute_name?: string;
  main_photo_url?: string;
  status: 'active' | 'inactive';
  community_ids?: string[];
  member_count?: number;
}

export interface PastoralMember {
  id: string;
  pastoral_id: string;
  person_id: string;
  person_name?: string;
  role: 'member' | 'coordinator' | 'substitute';
  joined_at: string;
  left_at?: string;
  status: 'active' | 'inactive';
  notes?: string;
}

export interface EventType {
  id: string;
  name: string;
  description?: string;
  requires_approval: boolean;
  status: 'active' | 'inactive';
}

export interface Space {
  id: string;
  community_id: string;
  community_name?: string;
  name: string;
  description?: string;
  capacity: number;
  main_photo_url?: string;
  allows_reservation: boolean;
  allows_waitlist: boolean;
  status: 'active' | 'inactive';
}

export interface Event {
  id: string;
  title: string;
  description?: string;
  event_type_id: string;
  event_type_name?: string;
  event_type_requires_approval?: boolean;
  community_id: string;
  community_name?: string;
  organizing_pastoral_id?: string;
  organizing_pastoral_name?: string;
  start_date: string;
  end_date: string;
  address?: string;
  location_details?: string;
  main_poster_url?: string;
  instagram_url?: string;
  facebook_url?: string;
  created_by_user_id?: string;
  created_by_user_name?: string;
  status: EventStatus;
  is_public: boolean;
  previous_version_data?: any;
  collaborating_pastoral_ids?: string[];
  created_at: string;
  updated_at: string;
}

export interface SpaceReservation {
  id: string;
  space_id: string;
  space_name?: string;
  start_time: string;
  end_time: string;
  requested_by_user_id: string;
  requester_name?: string;
  pastoral_id?: string;
  pastoral_name?: string;
  purpose: string;
  event_id?: string;
  event_title?: string;
  status: ReservationStatus;
  rejection_reason?: string;
  created_at: string;
}

export interface SpaceWaitlist {
  id: string;
  space_id: string;
  space_name?: string;
  start_time: string;
  end_time: string;
  requested_by_user_id: string;
  requester_name?: string;
  pastoral_id?: string;
  purpose: string;
  event_id?: string;
  status: WaitlistStatus;
  notified_at?: string;
  expires_at?: string;
  created_at: string;
}

export interface AuditLog {
  id: string;
  user_id?: string;
  user_email?: string;
  action: string;
  entity_name: string;
  entity_id?: string;
  old_values?: any;
  new_values?: any;
  ip_address?: string;
  user_agent?: string;
  result: string;
  details?: string;
  created_at: string;
}

export interface DashboardMetrics {
  upcoming_events_count: number;
  pending_approvals_count: number;
  pending_reservations_count: number;
  active_pastorals_count: number;
  total_participants_count: number;
  waitlist_count: number;
}


export interface SystemSetting {
  key: string;
  value: any;
  description?: string;
  updated_at?: string;
}
