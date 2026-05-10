CREATE UNIQUE INDEX IF NOT EXISTS uniq_active_referral_pair_unordered
    ON promo_codes (
                    LEAST(owner_user_id, used_by_user_id),
                    GREATEST(owner_user_id, used_by_user_id)
        )
    WHERE used_by_user_id IS NOT NULL
        AND status <> 'cancelled';