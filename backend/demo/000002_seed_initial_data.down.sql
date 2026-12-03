-- Migration 000002: Rollback Seed Data

DELETE FROM audit_logs;
DELETE FROM space_reservations;
DELETE FROM events;
DELETE FROM spaces;
DELETE FROM event_types;
DELETE FROM pastoral_members;
DELETE FROM pastoral_communities;
DELETE FROM pastorals;
DELETE FROM users;
DELETE FROM people;
DELETE FROM communities;
DELETE FROM parishes;
DELETE FROM system_settings;

