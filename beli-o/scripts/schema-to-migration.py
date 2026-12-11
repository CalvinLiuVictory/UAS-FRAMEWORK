#!/usr/bin/env python3
"""Membuat migration.sql awal dengan konvensi penamaan Prisma (User_pkey, User_email_key, Order_buyerId_fkey, dst.)
langsung dari prisma/schema.prisma. Dipakai karena `prisma migrate dev` tidak bisa mengunduh engine di lingkungan
pengembangan awal. Kebenarannya diperiksa CI (`prisma migrate diff --from-migrations ... --exit-code`).
Bila CI melaporkan selisih, hapus prisma/migrations lalu jalankan `npx prisma migrate dev --name init` di komputer tim."""
import re, sys
src = open(sys.argv[1]).read()
src = re.sub(r"//[^\n]*", "", src)
enums = {m[1]: m[2].split() for m in re.finditer(r"enum (\w+) \{([^}]*)\}", src)}
models = {m[1]: m[2] for m in re.finditer(r"model (\w+) \{(.*?)\n\}", src, re.S)}
T = {"String": "TEXT", "Int": "INTEGER", "Boolean": "BOOLEAN", "DateTime": "TIMESTAMP(3)"}
q = lambda names: ", ".join(f'"{n.strip()}"' for n in names.split(","))
out = []
for e, vals in enums.items():
    out.append(f'-- CreateEnum\nCREATE TYPE "{e}" AS ENUM ({", ".join(repr(v) for v in vals)});\n')
tables, idxs, fks = [], [], []
for name, body in models.items():
    cols, pk = [], None
    for line in body.strip().splitlines():
        line = line.strip()
        if not line: continue
        if line.startswith("@@"):
            f = re.search(r"\[(.*?)\]", line)[1]
            names = "_".join(x.strip() for x in f.split(","))
            if line.startswith("@@id"): pk = f
            elif line.startswith("@@unique"): idxs.append(f'-- CreateIndex\nCREATE UNIQUE INDEX "{name}_{names}_key" ON "{name}"({q(f)});\n')
            elif line.startswith("@@index"): idxs.append(f'-- CreateIndex\nCREATE INDEX "{name}_{names}_idx" ON "{name}"({q(f)});\n')
            continue
        m = re.match(r"(\w+)\s+(\w+)(\[\])?(\?)?\s*(.*)", line)
        col, typ, arr, opt, attrs = m.groups()
        if arr: continue
        if typ in models:
            r = re.search(r"@relation\(fields: \[(\w+)\], references: \[(\w+)\](?:, onDelete: (\w+))?", attrs)
            if r:
                fld = next(l for l in body.splitlines() if re.match(rf"\s*{r[1]}\s", l))
                optional = re.match(r"\s*\w+\s+\w+\?", fld) is not None
                od = {"Cascade": "CASCADE"}.get(r[3]) or ("SET NULL" if optional else "RESTRICT")
                fks.append(f'-- AddForeignKey\nALTER TABLE "{name}" ADD CONSTRAINT "{name}_{r[1]}_fkey" FOREIGN KEY ("{r[1]}") REFERENCES "{typ}"("{r[2]}") ON DELETE {od} ON UPDATE CASCADE;\n')
            continue
        sql = f'"{typ}"' if typ in enums else T[typ]
        d = f'    "{col}" {sql}' + ("" if opt else " NOT NULL")
        dm = re.search(r"@default\((\w+)(\(\))?\)", attrs)
        if dm:
            v = dm[1]
            if v == "now": d += " DEFAULT CURRENT_TIMESTAMP"
            elif v in ("true", "false") or v.isdigit(): d += f" DEFAULT {v}"
            elif v != "cuid": d += f" DEFAULT '{v}'"
        if re.search(r"@id\b", attrs): pk = f'"{col}"'.replace('"', "") ; pk = col
        if "@unique" in attrs: idxs.append(f'-- CreateIndex\nCREATE UNIQUE INDEX "{name}_{col}_key" ON "{name}"("{col}");\n')
        cols.append(d)
    cols.append(f'    CONSTRAINT "{name}_pkey" PRIMARY KEY ({q(pk)})')
    tables.append(f'-- CreateTable\nCREATE TABLE "{name}" (\n' + ",\n".join(cols) + "\n);\n")
print("\n".join(out + tables + idxs + fks))
