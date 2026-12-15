# S60 · Database diagram in Help

Open **Help → Database** and choose a table by workflow. Follow the arrows from a referencing column to its target. A solid line is a SQLite foreign key. A dashed line is an application link. Expand Relationships for the same references as a table. The column list includes primary key order and explicit NOT NULL constraints. Indexes include SQLite’s automatic indexes.

## Refresh after a schema change

1. Follow [the migration guidance](../../CONTRIBUTING.md). Run `make types` at the repository root. This also regenerates the API contract.
2. Review [the generated metadata](../../ui/src/app/pages/schema.json). Check new tables in [the workflow groups](../../ui/src/app/pages/database.ts). Ungrouped tables appear under Other. Review references without SQL constraints in [the generator](../../src/cmd/tsgen/schema.go).
3. Run `make types-check` and `cd src && go test ./cmd/tsgen`. The former runs in the existing contract gate. The latter compares two independent generations and checks discovery of a new foreign key and index. Use `make heavy-ui` for diagram or navigation changes.
4. Include the generated changes with the migration. The admin and demo builds bundle the same metadata offline.

Generation opens a new temporary database with the production schema and migrations. Only SQLite metadata is exported. No live database, Ghost configuration or network access is needed.
