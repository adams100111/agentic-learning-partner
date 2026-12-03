# Domain Pack Versioning and Migrations

## Semantic versioning

Every domain pack declares a semantic version.

```yaml
domain: go
version: 1.2.0
```

## Which part to bump

Platform mappings pin a pack with a caret-style range such as `>=0.1.0 <0.2.0`, so the version part to bump follows what a change does to existing mappings:

| Change | 0.x pack | 1.x and later |
|---|---|---|
| Breaking: rename, split, merge, reassess or remove a competency ID (needs migration metadata) | minor (`0.1.x` to `0.2.0`) | major |
| Additive: new competencies or areas, new `verifiedAgainst` keys, wording that keeps each ID's meaning | patch (`0.1.0` to `0.1.1`) | minor |

An additive release keeps every existing mapping valid without edits. A mapping that starts using the new IDs raises its floor to the version that added them (for example `>=0.1.1 <0.2.0`), so an older ALP reports the pack as out of range instead of each new ID as unknown.

## Breaking taxonomy changes

Renaming, splitting, merging, or removing competency IDs requires explicit migration metadata.

Example:

```yaml
migrations:
  - from: go.concurrency.sync
    to:
      - go.concurrency.mutexes
      - go.concurrency.coordination
    strategy: reassess
```

Historical evidence and assessments keep their original references for auditability.

Projection/migration tooling resolves old IDs according to explicit migration rules.

## Compatibility

Learning platforms that map content to competencies declare a compatible domain-pack version range.

Breaking pack upgrades require platform mapping migration.
