-- What a computer last measured about itself, as JSON. NULL until its ghost is
-- new enough to say.
ALTER TABLE machines ADD COLUMN profile TEXT;
-- What the person told the agent about it. One entry for each subject, as
-- {"purpose": {"text": "...", "at": "..."}}. A computer never writes here.
ALTER TABLE machines ADD COLUMN told TEXT NOT NULL DEFAULT '{}';
