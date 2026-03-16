# Migration scripts

- Scripts should be named using semver and have the `.sql` extension.
- Inline comments should be prefixed with a `--`
- All references to tenant-scoped tables and indexes should be wrapped with a `{{ tenant "<name>" }}`
- Global tables (e.g. `users`, `mailboxes` in 1.24.0) use literal table names without the tenant template.
