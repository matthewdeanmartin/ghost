# S60 · Database diagram in Help

**Future sprint.** Start after the substantive database changes have settled. This is a developer task. Ghost should never maintain its own documentation during a waking.

Generate from an empty temporary database opened with the production schema and migrations. Read table names, columns, primary keys, foreign keys and indexes from SQLite metadata. Keep a small reviewed list of logical references that SQLite does not declare. Draw those differently from enforced relationships. Group by workflow and provide an accessible table alongside the diagram in Help.

Read no production rows, paths, prompts or private configuration. Generate a deterministic artifact during development, include it in the offline UI and add a drift check to the existing schema or type gate. Recreate twice and compare bytes. Test an added table and foreign key, small screens, Workspace and Big Blue. If generation proves impractical, document the exact refresh and verification procedure for a developer agent and link it from the schema migration guide.
