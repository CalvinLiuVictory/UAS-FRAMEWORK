#!/usr/bin/env python3
"""Mengubah prisma/schema.prisma menjadi DDL PostgreSQL. Dipakai hanya bila `prisma migrate` tidak bisa dijalankan
(misalnya lingkungan tanpa akses unduh engine). Di komputer tim, gunakan `npx prisma migrate dev`."""
import re, sys
src = open(sys.argv[1]).read()
enums = {m[1]: m[2].split() for m in re.finditer(r"enum (\w+) \{([^}]*)\}", src)}
models = {m[1]: m[2] for m in re.finditer(r"model (\w+) \{(.*?)\n\}", src, re.S)}
T = {"String": "TEXT", "Int": "INTEGER", "Boolean": "BOOLEAN", "DateTime": "TIMESTAMP(3)"}
out = []
for e, vals in enums.items():
    out.append(f'CREATE TYPE "{e}" AS ENUM ({", ".join(repr(v) for v in vals)});')
fks, idx = [], []
for name, body in models.items():
    cols, cons = [], []
    for line in body.strip().splitlines():
        line = line.split("//")[0].strip()
        if not line: continue
        if line.startswith("@@"):
            f = re.findall(r"\[(.*?)\]", line)
            f = [", ".join(f'"{x.strip()}"' for x in g.split(",")) for g in f]
            if line.startswith("@@id"): cons.append(f"PRIMARY KEY ({f[0]})")
            elif line.startswith("@@unique"): cons.append(f"UNIQUE ({f[0]})")
            elif line.startswith("@@index"): idx.append(f'CREATE INDEX ON "{name}" ({f[0]});')
            continue
        m = re.match(r"(\w+)\s+(\w+)(\[\])?(\?)?\s*(.*)", line)
        col, typ, arr, opt, attrs = m.groups()
        if arr: continue
        if typ in models:
            r = re.search(r"@relation\(fields: \[(\w+)\], references: \[(\w+)\](?:, onDelete: (\w+))?", attrs)
            if r:
                act = {"Cascade": " ON DELETE CASCADE"}.get(r[3], "")
                fks.append(f'ALTER TABLE "{name}" ADD FOREIGN KEY ("{r[1]}") REFERENCES "{typ}" ("{r[2]}"){act};')
            continue
        sql = f'"{typ}"' if typ in enums else T[typ]
        d = f'"{col}" {sql}' + ("" if opt else " NOT NULL")
        if "@id" in attrs and "@@" not in attrs: d += " PRIMARY KEY"
        if "@unique" in attrs: d += " UNIQUE"
        dm = re.search(r"@default\((\w+)(\(\))?\)", attrs)
        if dm:
            v = dm[1]
            if v == "now": d += " DEFAULT CURRENT_TIMESTAMP"
            elif v in ("true", "false") or v.isdigit(): d += f" DEFAULT {v}"
            elif v != "cuid": d += f" DEFAULT '{v}'"
        cols.append(d)
    out.append(f'CREATE TABLE "{name}" (\n  ' + ",\n  ".join(cols + cons) + "\n);")
print("\n".join(out + idx + fks))
