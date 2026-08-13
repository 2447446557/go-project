import urllib.request
import json

token = "apiv3_rWv4RthSoq8JF5ZiKOiDEm4omyRXOjf_OGnnbMgFmFZLEsMWCu66wm31qimPjfw4v87GH0X_ILCbKAv0wauNMQ"
host = "http://10.253.110.205:8181"
headers = {
    "Authorization": "Bearer " + token,
    "Content-Type": "application/json",
    "Accept": "application/json",
}

def sql(q, db="dirac_2d"):
    body = json.dumps({"db": db, "q": q}).encode()
    req = urllib.request.Request(host + "/api/v3/query_sql", data=body, headers=headers, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            return json.loads(r.read().decode())
    except Exception as e:
        data = getattr(e, "read", lambda: b"")()
        return {"error": str(e), "body": data.decode(errors="ignore")[:1000]}

print("all schemas", sql("SELECT DISTINCT table_schema FROM information_schema.tables"))
print("all tables count", sql("SELECT COUNT(*) AS c FROM information_schema.tables"))
print("all columns count", sql("SELECT COUNT(*) AS c FROM information_schema.columns"))
print("tables any", sql("SELECT table_schema, table_name FROM information_schema.tables LIMIT 200"))
print("columns any", sql("SELECT table_name, column_name FROM information_schema.columns WHERE column_name IN ('deml_','lcw','st','sc','te','hum','fa_co') OR column_name LIKE '%lcw%' LIMIT 100"))

# try influxql endpoint variants
for path in ["/api/v3/query_influxql", "/query", "/api/v2/query"]:
    for payload in [
        {"db": "dirac_2d", "q": "SHOW MEASUREMENTS"},
        {"database": "dirac_2d", "q": "SHOW MEASUREMENTS"},
        {"db": "dirac_2d", "query": "SHOW MEASUREMENTS"},
    ]:
        body = json.dumps(payload).encode()
        req = urllib.request.Request(host + path, data=body, headers=headers, method="POST")
        try:
            with urllib.request.urlopen(req, timeout=20) as r:
                print("OK", path, payload, r.read()[:300])
                break
        except Exception as e:
            data = getattr(e, "read", lambda: b"")()
            print("FAIL", path, type(e).__name__, data[:200])
