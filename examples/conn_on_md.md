db.json
```json
{
  "db-sqlite": "sqlite://[db-path]",
  "db-redis": "redis[s]://[[username][:password]@][host][:port][/db-number]"
}
```

db=db-sqlite|name=createtable
```sql
CREATE TABLE todo (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT,
    is_done INTEGER
);
```

result:
---
|  |
||
---

db=db-redis|name=set-hello
```redis
SET hello world
```

result:
---
```
OK
```
---

