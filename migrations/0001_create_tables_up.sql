CREATE TABLE users (
                       id BIGSERIAL PRIMARY KEY,
                       telegram_id BIGINT UNIQUE NOT NULL,
                       name TEXT,
                       role TEXT NOT NULL DEFAULT 'user',
                       created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE promo_codes (
                             id BIGSERIAL PRIMARY KEY,
                             code VARCHAR(8) UNIQUE NOT NULL,
                             owner_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                             used_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
                             status TEXT NOT NULL DEFAULT 'issued',
                             is_active BOOLEAN NOT NULL DEFAULT true,
                             created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
                             used_at TIMESTAMPTZ,
                             completed_at TIMESTAMPTZ,
                             redeemed_at TIMESTAMPTZ,
                             cancelled_at TIMESTAMPTZ
);

CREATE TABLE bot_states (
                            telegram_id BIGINT PRIMARY KEY,
                            state TEXT NOT NULL,
                            payload JSONB,
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_promo_codes_code ON promo_codes (code);
CREATE INDEX idx_promo_codes_owner ON promo_codes (owner_user_id);
CREATE INDEX idx_promo_codes_status ON promo_codes (status);
CREATE INDEX idx_promo_codes_used_by ON promo_codes (used_by_user_id);

ALTER TABLE users
    ADD CONSTRAINT users_role_check
        CHECK (role IN ('user', 'admin'));

ALTER TABLE promo_codes
    ADD CONSTRAINT promo_codes_status_check
        CHECK (status IN ('issued', 'pending', 'completed', 'redeemed', 'cancelled'));