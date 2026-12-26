-- Old group plans have no unambiguous owner. Preserve their history and require
-- the administrator to pick an account before they can send another request.
ALTER TABLE quality_inspection_plans
    ADD COLUMN account_id BIGINT,
    ALTER COLUMN group_id DROP NOT NULL,
    ADD CONSTRAINT quality_inspection_plans_account_model_key UNIQUE (account_id, model);
UPDATE quality_inspection_plans SET enabled = false, schedule_enabled = false, revision = revision + 1
WHERE account_id IS NULL;
ALTER TABLE quality_inspection_questions DROP CONSTRAINT quality_inspection_questions_kind_ck,
    ADD CONSTRAINT quality_inspection_questions_kind_ck CHECK (kind IN ('number','choice','json','drawing','reference','exact','contains'));
ALTER TABLE quality_inspection_results
    ADD COLUMN question_title VARCHAR(80) NOT NULL DEFAULT '',
    ADD COLUMN prompt TEXT NOT NULL DEFAULT '';
