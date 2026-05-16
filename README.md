Go JWT Auth example

Quick start (requires Docker):

1. Build and run:

```bash
docker compose up --build
```

2. Register:

```bash
curl -X POST http://localhost:8080/register -H "Content-Type: application/json" -d '{"username":"joe","email":"joe@example.com","password":"pass"}'
```

3. Login:

```bash
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"email":"joe@example.com","password":"pass"}'
```

This project provides `/register`, `/login` and an example protected endpoint `/protected` guarded by JWT middleware.
