\set ON_ERROR_STOP on
DO $$ DECLARE n integer; BEGIN
 SELECT count(*) INTO n FROM pg_class c JOIN pg_namespace s ON s.oid=c.relnamespace WHERE s.nspname='public' AND c.relkind='r' AND c.relrowsecurity AND c.relname IN ('parishes','communities','people','users','pastorals','pastoral_communities','pastoral_members','event_types','spaces','event_recurrences','events','event_collaborators','event_approvals','space_reservations','space_waitlist','images','social_accounts','social_publications','system_settings','audit_logs');
 IF n <> 20 THEN RAISE EXCEPTION 'Expected 20 RLS-protected tables, got %', n; END IF;
 IF EXISTS (SELECT 1 FROM pg_tables WHERE schemaname='public' AND (has_table_privilege('anon',format('%I.%I',schemaname,tablename),'SELECT,INSERT,UPDATE,DELETE') OR has_table_privilege('authenticated',format('%I.%I',schemaname,tablename),'SELECT,INSERT,UPDATE,DELETE'))) THEN RAISE EXCEPTION 'Unexpected direct API access'; END IF;
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='space_reservations_no_confirmed_overlap' AND contype='x') THEN RAISE EXCEPTION 'Missing exclusion constraint'; END IF;
END $$;
