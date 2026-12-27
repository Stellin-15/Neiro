# First run

From the repository root.

1. Copy `.env.example` to `.env`. Set `POSTGRES_PASSWORD` (letters and digits only).
2. Start everything:
   `docker compose --env-file .env -f deploy/compose/compose.yaml up --build -d`
3. Create your account (it asks for email, name and password):
   `docker compose --env-file .env -f deploy/compose/compose.yaml run --rm api owner create`

No email is sent anywhere. The address is only the name you sign in with.

## Inviting someone
Create an invite (a web page for this is still to come), then send the link yourself. It lasts 7 days and
works once. Anyone holding it can use it, so revoke it if it goes astray.
