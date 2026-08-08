-- 000003_create_catalog_tables.up.sql
-- cars, car_images, variants, stocks

CREATE TABLE cars (
  id                BIGSERIAL PRIMARY KEY,
  slug              VARCHAR(160) NOT NULL UNIQUE,
  name              VARCHAR(160) NOT NULL,
  category          VARCHAR(80),
  short_description TEXT,
  description       TEXT,
  status            car_status NOT NULL DEFAULT 'DRAFT',
  created_by        BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_by        BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_cars_status ON cars (status);

CREATE TABLE car_images (
  id         BIGSERIAL PRIMARY KEY,
  car_id     BIGINT NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
  url        TEXT NOT NULL,
  position   INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_car_images_car_id ON car_images (car_id);

CREATE TABLE variants (
  id           BIGSERIAL PRIMARY KEY,
  car_id       BIGINT NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
  name         VARCHAR(160) NOT NULL,
  price        NUMERIC(14, 2) NOT NULL,
  transmission VARCHAR(40),
  color        VARCHAR(80),
  specs        JSONB NOT NULL DEFAULT '{}',
  is_active    BOOLEAN NOT NULL DEFAULT TRUE,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_variants_car_name UNIQUE (car_id, name)
);

CREATE INDEX idx_variants_car_id ON variants (car_id);

CREATE TABLE stocks (
  id         BIGSERIAL PRIMARY KEY,
  variant_id BIGINT NOT NULL UNIQUE REFERENCES variants(id) ON DELETE CASCADE,
  status     availability_status NOT NULL DEFAULT 'AVAILABLE',
  quantity   INT,
  updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
