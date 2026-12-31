---
title: "Postgres API Reference"
description: "The postgres addon API, available to addon scripts as the postgres global"
weight: 52
---

## Methods / Properties

<a id="create"></a>

### create

Creates a new database in Postgres. The database will only be created if it does not already exist.

```javascript
create(database, schema, force)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `database` | string | Database name. The owner will be the same as the database, e.g. `mydb` will yield a user `mydb` |
| `schema` | `Array<string>` | An optional list of schemas to create, schemas will be owned by the database user |
| `force` | boolean | If true, the existing database will be dropped and recreated. |

**Returns**

`Postgres`

<a id="runLocalScript"></a>

### runLocalScript

Applies a local SQL script to a target database.

```javascript
runLocalScript(localSource, targetDatabase)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `localSource` | string | Filename of your local SQL script; the filename must be relative to the addon's *.ek.js file |
| `targetDatabase` | string | The database in which to apply the SQL script |

**Returns**

`Postgres`

## Types

### SchemaOpts

| Name | Type | Description |
|---|---|---|
| `schemas` | `Array<string>` | Name of additional schemas. |