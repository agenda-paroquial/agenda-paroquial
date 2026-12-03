CREATE FUNCTION agenda_private.is_storage_admin()
RETURNS boolean
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = ''
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.users AS u
    JOIN auth.sessions AS s ON s.user_id = u.supabase_user_id
    WHERE u.supabase_user_id = auth.uid()
      AND u.role = 'admin'
      AND u.status = 'active'
      AND pg_catalog.lower(u.email) = pg_catalog.lower(auth.jwt() ->> 'email')
      AND s.id::text = (auth.jwt() ->> 'session_id')
      AND (s.not_after IS NULL OR s.not_after > pg_catalog.now())
  )
$$;
REVOKE ALL ON FUNCTION agenda_private.is_storage_admin() FROM PUBLIC;
GRANT USAGE ON SCHEMA agenda_private TO authenticated;
GRANT EXECUTE ON FUNCTION agenda_private.is_storage_admin() TO authenticated;

CREATE POLICY agenda_images_admin_select ON storage.objects FOR SELECT TO authenticated
USING (bucket_id = 'agenda-images' AND (SELECT agenda_private.is_storage_admin()));

CREATE POLICY agenda_images_admin_insert ON storage.objects FOR INSERT TO authenticated
WITH CHECK (
  bucket_id = 'agenda-images'
  AND name ~ '^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
  AND (SELECT agenda_private.is_storage_admin())
);

CREATE POLICY agenda_images_admin_delete ON storage.objects FOR DELETE TO authenticated
USING (bucket_id = 'agenda-images' AND (SELECT agenda_private.is_storage_admin()));
