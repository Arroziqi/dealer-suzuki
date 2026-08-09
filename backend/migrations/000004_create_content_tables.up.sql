-- 000004_create_content_tables.up.sql
-- promos, promo_cars, vouchers, banners, news, faqs

CREATE TABLE promos (
  id          BIGSERIAL PRIMARY KEY,
  title       VARCHAR(200) NOT NULL,
  slug        VARCHAR(160) NOT NULL UNIQUE,
  description TEXT,
  banner_url  TEXT,
  benefit     TEXT,
  terms       TEXT,
  start_date  TIMESTAMPTZ,
  end_date    TIMESTAMPTZ,
  status      promo_status NOT NULL DEFAULT 'DRAFT',
  cta_label   VARCHAR(80),
  cta_url     TEXT,
  created_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_promos_status_dates ON promos (status, start_date, end_date);

CREATE TABLE promo_cars (
  id         BIGSERIAL PRIMARY KEY,
  promo_id   BIGINT NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  car_id     BIGINT NOT NULL REFERENCES cars(id) ON DELETE CASCADE,
  variant_id BIGINT REFERENCES variants(id) ON DELETE CASCADE,
  CONSTRAINT uq_promo_car_variant UNIQUE (promo_id, car_id, variant_id)
);

CREATE TABLE vouchers (
  id          BIGSERIAL PRIMARY KEY,
  code        VARCHAR(60) NOT NULL UNIQUE,
  promo_id    BIGINT NOT NULL REFERENCES promos(id) ON DELETE CASCADE,
  start_date  TIMESTAMPTZ,
  end_date    TIMESTAMPTZ,
  status      voucher_status NOT NULL DEFAULT 'ACTIVE',
  usage_limit INT,
  used_count  INT NOT NULL DEFAULT 0,
  created_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE banners (
  id          BIGSERIAL PRIMARY KEY,
  title       VARCHAR(200),
  image_url   TEXT NOT NULL,
  cta_label   VARCHAR(80),
  cta_url     TEXT,
  destination VARCHAR(200),
  start_date  TIMESTAMPTZ,
  end_date    TIMESTAMPTZ,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  position    INT NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE news (
  id              BIGSERIAL PRIMARY KEY,
  title           VARCHAR(200) NOT NULL,
  slug            VARCHAR(160) NOT NULL UNIQUE,
  thumbnail_url   TEXT,
  content         TEXT NOT NULL,
  author          VARCHAR(120),
  status          content_status NOT NULL DEFAULT 'DRAFT',
  published_at    TIMESTAMPTZ,
  seo_title       VARCHAR(200),
  seo_description TEXT,
  created_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_by      BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_news_status_published ON news (status, published_at);

CREATE TABLE faqs (
  id          BIGSERIAL PRIMARY KEY,
  question    TEXT NOT NULL,
  answer      TEXT NOT NULL,
  category    VARCHAR(80),
  sort_order  INT NOT NULL DEFAULT 0,
  status      content_status NOT NULL DEFAULT 'DRAFT',
  created_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  updated_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
