-- The server credential is provisioned separately. This role starts without a login.
CREATE ROLE agenda_backend_runtime NOLOGIN NOINHERIT NOSUPERUSER
  NOCREATEROLE NOCREATEDB NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 12;
GRANT USAGE ON SCHEMA public TO agenda_backend_runtime;

GRANT SELECT ON public.parishes, public.communities, public.pastorals,
  public.pastoral_communities, public.event_types, public.spaces,
  public.events, public.event_collaborators, public.event_approvals,
  public.space_reservations, public.space_waitlist, public.people,
  public.pastoral_members, public.images, public.system_settings, public.audit_logs
  TO agenda_backend_runtime;
GRANT SELECT (id, email, name, person_id, google_id, avatar_url, role,
  status, last_login_at, created_at, updated_at, supabase_user_id)
  ON public.users TO agenda_backend_runtime;
GRANT INSERT ON public.communities, public.pastorals, public.pastoral_communities,
  public.events, public.event_collaborators, public.event_approvals,
  public.space_reservations, public.space_waitlist, public.people,
  public.pastoral_members, public.images, public.spaces TO agenda_backend_runtime;
GRANT INSERT (key, value, updated_at, updated_by_user_id)
  ON public.system_settings TO agenda_backend_runtime;
GRANT INSERT ON public.audit_logs TO agenda_backend_runtime;

GRANT UPDATE (role, updated_at, last_login_at) ON public.users TO agenda_backend_runtime;
GRANT UPDATE (name, pastor_name, address, city, state, zip_code, phone, email,
  description, website, instagram, facebook, latitude, longitude, google_maps_url,
  main_photo_url, is_active, updated_at) ON public.parishes TO agenda_backend_runtime;
GRANT UPDATE (name, patron_saint, address, phone, email, description, instagram,
  facebook, latitude, longitude, google_maps_url, main_photo_url, status, updated_at)
  ON public.communities TO agenda_backend_runtime;
GRANT UPDATE (name, description, coordinator_person_id, substitute_person_id,
  main_photo_url, status, updated_at) ON public.pastorals TO agenda_backend_runtime;
GRANT UPDATE (status, left_at, updated_at) ON public.pastoral_members TO agenda_backend_runtime;
GRANT UPDATE (full_name, birth_date, gender, profile_photo_url, status, updated_at)
  ON public.people TO agenda_backend_runtime;
GRANT UPDATE (name, description, requires_approval, status, updated_at)
  ON public.event_types TO agenda_backend_runtime;
GRANT UPDATE (community_id, name, description, capacity, main_photo_url,
  allows_reservation, allows_waitlist, status, updated_at) ON public.spaces TO agenda_backend_runtime;
GRANT UPDATE (title, description, event_type_id, community_id, organizing_pastoral_id,
  start_date, end_date, address, location_details, main_poster_url, instagram_url,
  facebook_url, status, is_public, previous_version_data, updated_at)
  ON public.events TO agenda_backend_runtime;
GRANT UPDATE (status, rejection_reason, updated_at)
  ON public.space_reservations TO agenda_backend_runtime;
GRANT UPDATE (status, notified_at, expires_at, updated_at)
  ON public.space_waitlist TO agenda_backend_runtime;
GRANT UPDATE (is_main) ON public.images TO agenda_backend_runtime;
GRANT UPDATE (value, updated_at, updated_by_user_id) ON public.system_settings TO agenda_backend_runtime;
GRANT DELETE ON public.pastoral_communities, public.event_collaborators, public.images
  TO agenda_backend_runtime;

DO $$
DECLARE
  relation text;
  operation text;
BEGIN
  FOREACH relation IN ARRAY ARRAY[
    'parishes','communities','people','users','pastorals','pastoral_communities',
    'pastoral_members','event_types','spaces','events','event_collaborators',
    'event_approvals','space_reservations','space_waitlist','images','system_settings','audit_logs'
  ] LOOP
    FOREACH operation IN ARRAY ARRAY['SELECT','INSERT','UPDATE','DELETE'] LOOP
      IF has_any_column_privilege('agenda_backend_runtime', format('public.%I', relation),
           CASE WHEN operation = 'DELETE' THEN 'SELECT' ELSE operation END) AND operation <> 'DELETE'
         OR has_table_privilege('agenda_backend_runtime', format('public.%I', relation), operation) THEN
        EXECUTE format('CREATE POLICY agenda_runtime_%s ON public.%I FOR %s TO agenda_backend_runtime %s',
          lower(operation), relation, operation,
          CASE operation
            WHEN 'INSERT' THEN 'WITH CHECK (true)'
            WHEN 'UPDATE' THEN 'USING (true) WITH CHECK (true)'
            ELSE 'USING (true)'
          END);
      END IF;
    END LOOP;
  END LOOP;
END $$;
