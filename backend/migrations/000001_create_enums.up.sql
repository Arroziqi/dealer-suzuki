-- 000001_create_enums.up.sql
-- Enums untuk Suzuki Sales Platform

CREATE TYPE user_role AS ENUM ('ADMIN', 'SALES');

CREATE TYPE car_status AS ENUM ('DRAFT', 'PUBLISHED', 'ARCHIVED');

CREATE TYPE content_status AS ENUM ('DRAFT', 'PUBLISHED', 'UNPUBLISHED', 'ARCHIVED');

CREATE TYPE promo_status AS ENUM ('DRAFT', 'PUBLISHED', 'UNPUBLISHED');

CREATE TYPE availability_status AS ENUM ('AVAILABLE', 'LIMITED', 'OUT_OF_STOCK');

CREATE TYPE lead_source AS ENUM (
  'homepage',
  'product_detail',
  'promo',
  'simulation',
  'landing_page',
  'campaign',
  'chat',
  'other'
);

CREATE TYPE lead_status AS ENUM ('NEW', 'CONTACTED', 'FOLLOW_UP', 'QUALIFIED', 'CONVERTED', 'CLOSED');

CREATE TYPE voucher_status AS ENUM ('ACTIVE', 'INACTIVE');

CREATE TYPE notification_type AS ENUM ('new_lead');

CREATE TYPE timeline_event AS ENUM ('created', 'status_changed', 'note_added', 'contacted', 'converted', 'closed');
