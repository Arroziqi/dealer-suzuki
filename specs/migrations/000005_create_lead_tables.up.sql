-- 000005_create_lead_tables.up.sql
-- simulations, leads, lead_notes, lead_timeline

CREATE TABLE simulations (
  id            BIGSERIAL PRIMARY KEY,
  car_id        BIGINT REFERENCES cars(id) ON DELETE SET NULL,
  variant_id    BIGINT REFERENCES variants(id) ON DELETE SET NULL,
  price         NUMERIC(14, 2),
  dp            NUMERIC(14, 2),
  tenor         INT,
  interest_rate NUMERIC(5, 2),
  installment   NUMERIC(14, 2),
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE leads (
  id                BIGSERIAL PRIMARY KEY,
  name              VARCHAR(120) NOT NULL,
  whatsapp          VARCHAR(20) NOT NULL,
  email             VARCHAR(255),
  source            lead_source NOT NULL,
  car_id            BIGINT REFERENCES cars(id) ON DELETE SET NULL,
  variant_id        BIGINT REFERENCES variants(id) ON DELETE SET NULL,
  promo_id          BIGINT REFERENCES promos(id) ON DELETE SET NULL,
  simulation_id     BIGINT REFERENCES simulations(id) ON DELETE SET NULL,
  message           TEXT,
  status            lead_status NOT NULL DEFAULT 'NEW',
  assigned_sales_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  idempotency_key   VARCHAR(100) UNIQUE,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_leads_status_created ON leads (status, created_at);
CREATE INDEX idx_leads_source ON leads (source);
CREATE INDEX idx_leads_assigned ON leads (assigned_sales_id);

CREATE TABLE lead_notes (
  id         BIGSERIAL PRIMARY KEY,
  lead_id    BIGINT NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
  note       TEXT NOT NULL,
  author_id  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_lead_notes_lead_id ON lead_notes (lead_id);

CREATE TABLE lead_timeline (
  id          BIGSERIAL PRIMARY KEY,
  lead_id     BIGINT NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
  event       timeline_event NOT NULL,
  description TEXT,
  data        JSONB NOT NULL DEFAULT '{}',
  created_by  BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_lead_timeline_lead ON lead_timeline (lead_id, created_at);
