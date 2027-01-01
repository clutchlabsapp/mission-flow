# Writes demo/sample-data.json: made-up records for the browser demo.
# Run it again after changing it: python3 demo/make-sample-data.py
import json, random
random.seed(7)
out = []
def add(obj, key, data): out.append({"object": obj, "key": key, "data": data})
def days(n): return {"$days": n}

groups = [
 ("riverside", "Riverside Community Foundation", "foundation", "Portland", "OR"),
 ("northwind", "Northwind Builders", "company", "Seattle", "WA"),
 ("hope", "Hope Street Church", "congregation", "Tacoma", "WA"),
 ("lincoln", "Lincoln Middle School", "school", "Portland", "OR"),
 ("okafor", "Okafor Household", "household", "Portland", "OR"),
 ("nguyen", "Nguyen Family", "family", "Vancouver", "WA"),
 ("greenways", "Greenways Coalition", "coalition", "Salem", "OR"),
 ("county", "Multnomah County Parks", "government", "Portland", "OR"),
]
for key, name, typ, city, state in groups:
    add("group", key, {"name": name, "type": typ, "city": city, "state": state, "country": "US",
        "website": f"https://{key}.example.org", "email": f"hello@{key}.example.org"})

first = ["Amara","Ben","Carmen","Dev","Elena","Femi","Grace","Hiro","Isabel","Jamal","Kai","Lena",
         "Marcus","Nia","Omar","Priya","Quinn","Rosa","Sam","Tariq","Uma","Victor","Wren","Yusuf"]
last = ["Okafor","Nguyen","Alvarez","Patel","Rossi","Adeyemi","Kim","Tanaka","Garcia","Brooks","Silva","Novak",
        "Reed","Mensah","Haddad","Shah","Ellis","Moreno","Lee","Aziz","Iyer","Castro","Hayes","Demir"]
last[0] = "Okafor"; last[14] = "Okafor"; last[1] = "Nguyen"; last[9] = "Nguyen"
types = ["supporter","volunteer","supporter","participant","board","supporter","volunteer","staff"]
pronouns = ["she/her","he/him","they/them","she/her","he/him","she/they","he/him","she/her"]
home = {"Okafor": "okafor", "Nguyen": "nguyen"}
people = []
for i, (f, l) in enumerate(zip(first, last)):
    key = f"{f.lower()}-{l.lower()}"
    people.append(key)
    data = {"firstName": f, "lastName": l, "personType": types[i % len(types)], "pronouns": pronouns[i % len(pronouns)]}
    if i % 7 == 6:
        data["doNotContact"] = True
    else:
        data["email"] = f"{f.lower()}.{l.lower()}@example.org"
        if i % 3 == 0: data["phone"] = f"(503) 555-01{i:02d}"
    if l in home: data["primaryGroup"] = "@" + home[l]
    elif i % 5 == 0: data["primaryGroup"] = "@" + random.choice(["northwind","hope","lincoln"])
    add("person", key, data)

for p in people:
    l = p.split("-")[1]
    if l in home:
        add("membership", None, {"person": "@"+p, "group": "@"+home[l], "role": "member", "isPrimary": True})
add("membership", None, {"person": "@"+people[4], "group": "@greenways", "role": "boardMember", "startDate": days(-400)})
add("membership", None, {"person": "@"+people[7], "group": "@northwind", "role": "employee", "startDate": days(-900)})

add("initiative", "spring", {"name": "Spring Appeal", "type": "appeal", "status": "active", "startDate": days(-45), "endDate": days(45), "goalAmount": 25000,
    "description": "Our yearly appeal for the after-school program."})
add("initiative", "gala", {"name": "Riverside Gala", "type": "event", "status": "planned", "startDate": days(30), "endDate": days(30), "goalAmount": 40000})
add("initiative", "cleanup", {"name": "Park Cleanup Day", "type": "volunteerDrive", "status": "completed", "startDate": days(-60), "endDate": days(-60)})

statuses = ["attended","attended","registered","noShow","attended","declined"]
for i, p in enumerate(people[:14]):
    add("participation", None, {"person": "@"+p, "initiative": "@cleanup", "status": statuses[i % len(statuses)], "participationDate": days(-60)})
for p in people[10:18]:
    add("participation", None, {"person": "@"+p, "initiative": "@gala", "status": "registered"})

methods = ["card","check","bankTransfer","cash"]
for i in range(36):
    p = people[(i * 5) % len(people)]
    stage = "received" if i % 6 else "pledged"
    add("transaction", None, {"direction": "incoming", "amount": random.choice([25,50,50,100,100,250,500,1000]),
        "stage": stage, "transactionDate": days(-random.randint(1, 330)), "method": methods[i % 4],
        "person": "@"+p, "initiative": "@spring" if i % 3 == 0 else None, "restriction": "unrestricted"})
add("transaction", None, {"direction": "incoming", "amount": 15000, "stage": "committed", "transactionDate": days(-20),
    "method": "bankTransfer", "group": "@riverside", "initiative": "@spring", "restriction": "programRestricted"})
add("transaction", None, {"direction": "incoming", "amount": 5000, "stage": "received", "transactionDate": days(-75),
    "method": "check", "group": "@northwind", "restriction": "unrestricted"})

subjects = [("Thank-you call", "call"), ("Coffee to talk about the gala", "meeting"), ("Sent the appeal letter", "email"),
            ("Met at the cleanup", "event"), ("Asked about volunteering", "note")]
for i in range(18):
    s, t = subjects[i % len(subjects)]
    add("interaction", None, {"subject": s, "type": t, "interactionDate": days(-random.randint(1, 45)),
        "person": "@"+people[(i * 3) % len(people)], "summary": "A short note about how it went."})

tasks = [("Send gala invitations", "open", "high", 7), ("Call new volunteers", "inProgress", "normal", 3),
         ("Write the grant report for Riverside", "open", "high", 14), ("Update the board list", "waiting", "low", 21),
         ("Order T-shirts for the cleanup", "done", "normal", -65), ("Thank Northwind for their gift", "done", "normal", -70)]
for i, (s, st, pr, d) in enumerate(tasks):
    add("task", None, {"subject": s, "status": st, "priority": pr, "dueDate": days(d), "person": "@"+people[i*2]})

add("relationship", None, {"person": "@"+people[0], "relatedPerson": "@"+people[14], "type": "spouse"})
add("relationship", None, {"person": "@"+people[1], "relatedPerson": "@"+people[9], "type": "sibling"})

for r in out:
    r["data"] = {k: v for k, v in r["data"].items() if v is not None}

# Shared views, a dashboard drawn from them, and a home page that shows it to
# everyone. These go to their own API addresses rather than /api/records.
def post(path, key, body): out.append({"post": path, "key": key, "body": body})
def view(key, name, obj, columns, filters=(), by=(), aggregates=({"function": "count"},)):
    post("/api/views", key, {"name": name, "visibility": "shared", "definition": {
        "objectApiName": obj, "columns": list(columns), "filters": list(filters),
        "summarizeBy": list(by), "aggregates": list(aggregates), "sorts": [], "rowLimit": 0, "showRows": False}})
total = {"function": "sum", "field": "amount"}
received = {"field": "stage", "op": "eq", "value": "received"}
view("v-received", "Gifts received", "transaction", ["name", "amount", "transactionDate"], [received], [], [total, {"function": "count"}])
view("v-method", "Gifts by method", "transaction", ["name", "amount"], [received], ["method"], [total])
view("v-stage", "Money by stage", "transaction", ["name", "amount"], [], ["stage"], [total])
view("v-spring", "Spring Appeal so far", "transaction", ["name", "amount"],
     [{"field": "initiative", "op": "eq", "value": "@spring"}], [], [total])
view("v-people", "People by type", "person", ["fullName"], [], ["personType"])
view("v-recent", "Interactions in the last 30 days", "interaction", ["subject", "interactionDate"],
     [{"field": "interactionDate", "op": "lastDays", "value": 30}])
view("v-tasks", "Open tasks", "task", ["subject", "status", "priority", "dueDate"],
     [{"field": "status", "op": "ne", "value": "done"}, {"field": "status", "op": "ne", "value": "cancelled"}])
post("/api/dashboards", "board", {"name": "Fundraising at a glance", "visibility": "shared",
    "description": "Sample figures from the demo's made-up records.", "tiles": [
    {"viewId": "@v-received", "kind": "metric", "measure": "sum:amount", "width": 1},
    {"viewId": "@v-spring", "kind": "gauge", "measure": "sum:amount", "target": 25000, "width": 1},
    {"viewId": "@v-recent", "kind": "metric", "measure": "count", "width": 1},
    {"viewId": "@v-people", "kind": "pie", "measure": "count", "width": 1},
    {"viewId": "@v-stage", "kind": "column", "measure": "sum:amount", "width": 2},
    {"viewId": "@v-method", "kind": "donut", "measure": "sum:amount", "width": 2},
    {"viewId": "@v-tasks", "kind": "table", "measure": "count", "width": 4}]})
post("/api/admin/home-pages", None, {"name": "Demo home", "layout": "100", "isDefault": True,
    "regions": [[{"type": "dashboard", "ref": "@board"}]]})
json.dump(out, open(__import__("os").path.join(__import__("os").path.dirname(__file__), "sample-data.json"), "w"), indent=1)
print(len(out))
