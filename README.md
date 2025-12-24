## Task API

Base URL: http://localhost:8080

### Create Task

#### POST /tasks

Request:
```
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Build a task API"
  }' \
  -w "\nStatus: %{http_code}\n"
```

Response (201 Created):
```
{
    "id": 1,
    "title": "Learn Go",
    "description": "Build a task API",
    "status": "todo",
    "created_at": "2025-12-24T06:41:12.560735+05:30",
    "updated_at": "2025-12-24T06:41:12.560735+05:30"
}
```

---

### List Tasks

#### GET /tasks

Request:
```
curl http://localhost:8080/tasks \
  -w "\nStatus: %{http_code}\n"
```

Response (200 OK):
```
[
    {
        "id": 1,
        "title": "Learn Go",
        "description": "Build a task API",
        "status": "todo",
        "created_at": "2025-12-24T06:41:12.560735+05:30",
        "updated_at": "2025-12-24T06:41:12.560735+05:30"
    }
]
```

---

### Get Task

#### GET /tasks/{id}

Request:
```
curl http://localhost:8080/tasks/1 \
  -w "\nStatus: %{http_code}\n"
```

Response (200 OK):
```
{
    "id": 1,
    "title": "Learn Go",
    "description": "Build a task API",
    "status": "todo",
    "created_at": "2025-12-24T06:41:12.560735+05:30",
    "updated_at": "2025-12-24T06:41:12.560735+05:30"
}
```
---

### Update Task

#### PUT /tasks/{id}

Request:
```
curl -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go deeply",
    "description": "Include concurrency",
    "status": "done"
  }' \
  -w "\nStatus: %{http_code}\n"
```

Response (200 OK):
```
{
    "id": 1,
    "title": "Learn Go deeply",
    "description": "Include concurrency",
    "status": "done",
    "created_at": "2025-12-24T06:41:12.560735+05:30",
    "updated_at": "2025-12-24T06:44:16.743963+05:30"
}
```

---

### Delete Task

#### DELETE /tasks/{id}

Request:
```
curl -X DELETE http://localhost:8080/tasks/1 \
  -w "\nStatus: %{http_code}\n"
```

Response:

204 No Content