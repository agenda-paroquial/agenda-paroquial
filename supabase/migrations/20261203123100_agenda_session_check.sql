CREATE SCHEMA IF NOT EXISTS agenda_private;
REVOKE ALL ON SCHEMA agenda_private FROM PUBLIC;
GRANT USAGE ON SCHEMA agenda_private TO agenda_backend_runtime;

CREATE FUNCTION agenda_private.session_is_live(session_uuid uuid, identity_uuid uuid)
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
  SELECT EXISTS (
    SELECT 1 FROM auth.sessions
    WHERE id = session_uuid AND user_id = identity_uuid
      AND (not_after IS NULL OR not_after > pg_catalog.now())
  )
$$;
REVOKE ALL ON FUNCTION agenda_private.session_is_live(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION agenda_private.session_is_live(uuid, uuid) TO agenda_backend_runtime;
