---
title: "Postgres API Reference"
---

## Methods / Properties

<a id="create"></a>

### create

Creates a new database in Postgres, the database will only be created if not exists

```javascript
create(database, schema, force)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `database` | string | Database name. Owner will the same as database, e.g. mydb, will yield a user mydb. |
| `schema` | `Array<string>` | An optional list of schemas to create, schemas will be owned by the database user |
| `force` | boolean | if true, the existing database will be dropped and recreated |

**Returns**

`Postgres`

<a id="runLocalScript"></a>

### runLocalScript

Applies a local sql script to a target database

```javascript
runLocalScript(localSource, targetDatabase)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `localSource` | string | Filename of your local SQL script, filename must be relative to the addon *.ek.js file |
| `targetDatabase` | string | The database in which to apply the SQL script |

**Returns**

`Postgres`

## Types

### SchemaOpts

| Name | Type | Description |
|---|---|---|
| `schemas` | `Array<string>` | Name of additional schemas. |