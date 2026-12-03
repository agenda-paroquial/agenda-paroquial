INSERT INTO storage.buckets (id, name, public, file_size_limit, allowed_mime_types)
VALUES ('agenda-images', 'agenda-images', false, 4194304,
        ARRAY['image/jpeg', 'image/png', 'image/gif', 'image/webp'])
ON CONFLICT (id) DO NOTHING;
