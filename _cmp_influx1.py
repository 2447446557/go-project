import urllib.request
import urllib.parse
import json

def q1(host, db, query):
    url = host.rstrip("/") + "/query?" + urllib.parse.urlencode({"db": db, "q": query})
    with urllib.request.urlopen(url, timeout=30) as r:
        return json.loads(r.read().decode())

host = "http://10.253.253.247:8086"

print("=== dirac_test field keys ===")
for m in ["00001", "0002572570210000", "00827"]:
    res = q1(host, "dirac_test", f'SHOW FIELD KEYS FROM "{m}"')
    print(m, json.dumps(res, ensure_ascii=False)[:1000])

res = q1(host, "dirac_test", 'SELECT * FROM "00001" ORDER BY time DESC LIMIT 1')
print("dirac_test sample", json.dumps(res, ensure_ascii=False)[:1500])

print("=== test_1 field keys ===")
res = q1(host, "test_1", 'SHOW FIELD KEYS FROM "2001_tr_fcc_kt_1"')
print(json.dumps(res, ensure_ascii=False)[:1500])
res = q1(host, "test_1", 'SELECT * FROM "2001_tr_fcc_kt_1" ORDER BY time DESC LIMIT 1')
print("test_1 sample", json.dumps(res, ensure_ascii=False)[:1500])

# also check dirac_pre / dirac_multi
for db in ["dirac_pre", "dirac_multi", "dirac_gk"]:
    try:
        res = q1(host, db, "SHOW MEASUREMENTS LIMIT 5")
        print(db, "measurements", json.dumps(res, ensure_ascii=False)[:500])
        vals = res.get("results", [{}])[0].get("series", [{}])[0].get("values", [])
        if vals:
            m = vals[0][0]
            fk = q1(host, db, f'SHOW FIELD KEYS FROM "{m}"')
            print(db, "fields of", m, json.dumps(fk, ensure_ascii=False)[:800])
    except Exception as e:
        print(db, "err", e)
