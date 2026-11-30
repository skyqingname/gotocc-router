-- Team keys are priced with the team's own per-group custom rates, independent of
-- the owner's personal rates. A group without a team rate uses the group default.
CREATE TABLE IF NOT EXISTS team_group_rate_multipliers (
    team_id         BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    group_id        BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    rate_multiplier DECIMAL(10,4) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (team_id, group_id)
);

-- Before this table, team keys were priced with the current owner's personal
-- rates. Each team starts from a copy of them, so prices do not change at upgrade.
INSERT INTO team_group_rate_multipliers (team_id, group_id, rate_multiplier)
SELECT m.team_id, r.group_id, r.rate_multiplier
FROM team_memberships m
JOIN teams t ON t.id = m.team_id AND t.deleted_at IS NULL
JOIN user_group_rate_multipliers r ON r.user_id = m.user_id AND r.rate_multiplier IS NOT NULL
WHERE m.role = 'owner'
ON CONFLICT (team_id, group_id) DO NOTHING;

COMMENT ON TABLE team_group_rate_multipliers IS 'Per-group custom rate multipliers for team keys, independent of personal rates';
