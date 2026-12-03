-- Prevent concurrent overlapping confirmed bookings, including approval and waitlist flows.
CREATE EXTENSION IF NOT EXISTS btree_gist;
DO $$ BEGIN
 IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'space_reservations_no_confirmed_overlap' AND conrelid = 'public.space_reservations'::regclass) THEN
 ALTER TABLE public.space_reservations ADD CONSTRAINT space_reservations_no_confirmed_overlap EXCLUDE USING gist (space_id WITH =, tstzrange(start_time, end_time, '[)') WITH &&) WHERE (status = 'confirmed');
 END IF;
END $$;
