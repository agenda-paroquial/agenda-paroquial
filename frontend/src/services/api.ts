import {
  Parish,
  Community,
  Person,
  User,
  Pastoral,
  PastoralMember,
  EventType,
  Space,
  Event,
  SpaceReservation,
  SpaceWaitlist,
  AuditLog,
  DashboardMetrics,
} from '../types';

// Vercel Hobby frontend-only deployment: configure VITE_API_BASE_URL with the
// public origin of the separately hosted API. Locally, the empty value keeps
// the existing /api/v1 path and the Vite proxy in vite.config.ts.
const API_ORIGIN = (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/+$/, '');
const API_BASE = `${API_ORIGIN}/api/v1`;
let sessionToken: string | null = null;
export function setSessionToken(token: string | null) { sessionToken = token; }


async function request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const token = sessionToken;
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE}${endpoint}`, {
    ...options,
    headers,
  });

  if (!response.ok) {
    let errorMsg = `Erro ${response.status}: ${response.statusText}`;
    try {
      const errorData = await response.json();
      if (errorData.error) errorMsg = errorData.error;
    } catch (_) {}
    throw new Error(errorMsg);
  }

  if (response.status === 204 || response.status === 202) return undefined as T;
  return response.json();
}

export const api = {
  // Auth
  recoverPassword: (email: string) => request<void>("/auth/recuperar-senha", { method: "POST", body: JSON.stringify({ email }) }),
  setPassword: (type: string, tokenHash: string, password: string) => request<void>("/auth/definir-senha", { method: "POST", body: JSON.stringify({ type, token_hash: tokenHash, password }) }),
  loginPassword: (email: string, password: string) =>
    request<{ token: string; user: User }>('/auth/login', {
      method: 'POST', body: JSON.stringify({ email, password }),
    }),
  logout: async () => {
    const token = sessionToken;
    if (!token) return;
    const res = await fetch(`${API_BASE}/auth/logout`, {method:'POST',headers:{Authorization:`Bearer ${token}`}});
    if (!res.ok) throw new Error('Não foi possível revogar a sessão no servidor.');
  },
  getMe: () => request<User>('/auth/me'),

  // Public
  getParish: () => request<Parish>('/public/parish'),
  getCommunities: () => request<Community[]>('/public/communities'),
  getCommunity: (id: string) => request<Community>(`/public/communities/${id}`),
  getPastorals: () => request<Pastoral[]>('/public/pastorals'),
  getPastoral: (id: string) => request<Pastoral>(`/public/pastorals/${id}`),
  getEventTypes: () => request<EventType[]>('/public/event-types'),
  getPublicEvents: (params?: {
    community_id?: string;
    pastoral_id?: string;
    event_type_id?: string;
    search?: string;
    start_date?: string;
    end_date?: string;
  }) => {
    const q = new URLSearchParams();
    if (params?.community_id) q.set('community_id', params.community_id);
    if (params?.pastoral_id) q.set('pastoral_id', params.pastoral_id);
    if (params?.event_type_id) q.set('event_type_id', params.event_type_id);
    if (params?.search) q.set('search', params.search);
    if (params?.start_date) q.set('start_date', params.start_date);
    if (params?.end_date) q.set('end_date', params.end_date);
    return request<Event[]>(`/public/events?${q.toString()}`);
  },
  getEvent: (id: string) => request<Event>(`/public/events/${id}`),
  getGoogleCalendarURL: (id: string) =>
    request<{ google_calendar_url: string }>(`/public/events/${id}/google-calendar`),
  getICSDownloadURL: (id: string) => `${API_BASE}/public/events/${id}/ics`,
  getPublicSpaces: () => request<Space[]>('/public/spaces'),

  // Dashboard
  getDashboardMetrics: () => request<DashboardMetrics>('/dashboard/metrics'),

  // Admin Events
  getAdminEvents: (status?: string) => {
    const q = status ? `?status=${status}` : '';
    return request<Event[]>(`/events${q}`);
  },
  createEvent: (event: Partial<Event>) =>
    request<Event>('/events', {
      method: 'POST',
      body: JSON.stringify(event),
    }),
  updateEvent: (id: string, event: Partial<Event>) =>
    request<Event>(`/events/${id}`, {
      method: 'PUT',
      body: JSON.stringify(event),
    }),
  duplicateEvent: (id: string) =>
    request<Event>(`/events/${id}/duplicate`, {
      method: 'POST',
    }),

  // Approvals
  getPendingApprovals: () => request<Event[]>('/approvals/pending'),
  reviewEvent: (id: string, decision: string, notes: string) =>
    request<{ message: string; decision: string }>(`/approvals/${id}/review`, {
      method: 'POST',
      body: JSON.stringify({ decision, notes }),
    }),
  getApprovalHistory: (id: string) => request<any[]>(`/approvals/${id}/history`),

  // Reservations
  getReservations: (spaceId?: string) => {
    const q = spaceId ? `?space_id=${spaceId}` : '';
    return request<SpaceReservation[]>(`/reservations${q}`);
  },
  createReservation: (res: Partial<SpaceReservation>) =>
    request<SpaceReservation>('/reservations', {
      method: 'POST',
      body: JSON.stringify(res),
    }),
  cancelReservation: (id: string) =>
    request<{ message: string; promoted_waitlist?: SpaceWaitlist }>(`/reservations/${id}`, {
      method: 'DELETE',
    }),

  // Waitlist
  getWaitlist: (spaceId?: string) => {
    const q = spaceId ? `?space_id=${spaceId}` : '';
    return request<SpaceWaitlist[]>(`/waitlist${q}`);
  },
  addToWaitlist: (item: Partial<SpaceWaitlist>) =>
    request<SpaceWaitlist>('/waitlist', {
      method: 'POST',
      body: JSON.stringify(item),
    }),
  confirmWaitlist: (id: string) =>
    request<{ message: string; reservation: SpaceReservation }>(`/waitlist/${id}/confirm`, {
      method: 'POST',
    }),

  // People & LGPD
  searchPeople: (query: string) => request<Person[]>(`/people/search?q=${encodeURIComponent(query)}`),
  getPerson: (id: string) => request<Person>(`/people/${id}`),
  createPerson: (p: Partial<Person>) =>
    request<Person>('/people', {
      method: 'POST',
      body: JSON.stringify(p),
    }),
  updatePerson: (id: string, p: Partial<Person>) =>
    request<Person>(`/people/${id}`, {
      method: 'PUT',
      body: JSON.stringify(p),
    }),
  getPersonHistory: (id: string) => request<PastoralMember[]>(`/people/${id}/history`),

  // Pastorals
  getPastoralMembers: (pastoralId: string) => request<PastoralMember[]>(`/pastorals/${pastoralId}/members`),
  addPastoralMember: (pastoralId: string, payload: { person_id: string; role: string; notes?: string }) =>
    request<{ message: string }>(`/pastorals/${pastoralId}/members`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  removePastoralMember: (pastoralId: string, personId: string) =>
    request<{ message: string }>(`/pastorals/${pastoralId}/members/${personId}`, {
      method: 'DELETE',
    }),
  getPastoralReports: () => request<any>('/pastorals/reports'),

  // Users & Roles
  getUsers: () => request<User[]>('/users'),
  updateUserRole: (userId: string, role: string) =>
    request<{ message: string; new_role: string }>(`/users/${userId}/role`, {
      method: 'PUT',
      body: JSON.stringify({ role }),
    }),

  // Audit Logs
  getAuditLogs: (params?: { entity_name?: string; action?: string; limit?: number; offset?: number }) => {
    const q = new URLSearchParams();
    if (params?.entity_name) q.set('entity_name', params.entity_name);
    if (params?.action) q.set('action', params.action);
    if (params?.limit) q.set('limit', params.limit.toString());
    if (params?.offset) q.set('offset', params.offset.toString());
    return request<{ data: AuditLog[]; total: number; limit: number; offset: number }>(`/audit-logs?${q.toString()}`);
  },

  // Settings
  getSettings: () => request<any[]>('/settings'),
  updateSetting: (key: string, value: any) =>
    request<{ message: string }>(`/settings/${key}`, {
      method: 'PUT',
      body: JSON.stringify({ value }),
    }),

  // Social
  getSocialAccounts: () => request<any[]>('/social/accounts'),
  createSocialAccount: (acc: any) =>
    request<any>('/social/accounts', {
      method: 'POST',
      body: JSON.stringify(acc),
    }),
  publishEvent: (payload: { event_id: string; social_account_id: string }) =>
    request<any>('/social/publish', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
