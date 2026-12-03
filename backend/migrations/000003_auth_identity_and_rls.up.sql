-- Link identities explicitly; existing emails do not automatically receive privileges.
ALTER TABLE public.users ADD COLUMN IF NOT EXISTS supabase_user_id UUID UNIQUE;
-- Application tables are accessed exclusively by the trusted Go API, not the Data API.
DO $$ DECLARE t TEXT; role_name TEXT; BEGIN
 FOREACH t IN ARRAY ARRAY['parishes','communities','people','users','pastorals','pastoral_communities','pastoral_members','event_types','spaces','event_recurrences','events','event_collaborators','event_approvals','space_reservations','space_waitlist','images','social_accounts','social_publications','system_settings','audit_logs'] LOOP
  EXECUTE format('ALTER TABLE public.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('REVOKE ALL ON TABLE public.%I FROM PUBLIC',t);
  FOREACH role_name IN ARRAY ARRAY['anon','authenticated'] LOOP
   IF EXISTS(SELECT 1 FROM pg_roles WHERE rolname=role_name) THEN
    EXECUTE format('REVOKE ALL ON TABLE public.%I FROM %I',t,role_name);
   END IF;
  END LOOP;
 END LOOP;
END $$;
