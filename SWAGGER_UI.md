# Student API — Swagger UI Guide

This guide explains how to open and use the interactive Swagger UI for the Student API. The UI displays the API operations from the embedded [OpenAPI specification](./internal/http/openapi.yaml).

## Open Swagger UI

1. Configure the application with a writable SQLite database path. For example, set `storage_path` in `config/local.yaml` to `storage/students.db`.
2. Start the API from the repository root:

   ```sh
   go run ./cmd/students-api -config config/local.yaml
   ```

3. Open [http://localhost:8082/swagger/](http://localhost:8082/swagger/) in a browser.

The raw OpenAPI document is available at [http://localhost:8082/swagger/openapi.yaml](http://localhost:8082/swagger/openapi.yaml). Swagger UI loads its assets from a CDN, so the browser needs internet access to render the interactive page.

## Use the interface

1. Expand an operation to see its request schema, parameters, and responses.
2. Select **Try it out**, enter any required values, then select **Execute** to send the request to the running API.
3. To call a protected student operation, first register or log in using the admin operations below. Copy the `token` returned by login, select **Authorize**, and enter the token. Swagger UI adds the `Bearer` authorization scheme to protected requests.

## API operations

### Documentation

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/swagger/` | Serve the Swagger UI page |
| `GET` | `/swagger/openapi.yaml` | Serve the OpenAPI specification |

### Admin

| Method | Path | Description | Success |
| --- | --- | --- | --- |
| `POST` | `/api/admin/register` | Register an admin with `email` and `password` | `201` |
| `POST` | `/api/admin/login` | Authenticate and return a JWT | `200` |
| `POST` | `/api/admin/forgot-password` | Request a password-reset token using `email` | `200` |
| `POST` | `/api/admin/reset-password` | Set a password using `token` and `new_password` | `200` |

When two-factor authentication is enabled for an account, include its current authenticator code as `code` in the login request. Login may return `200` with `is_2fa_required: true` when a code is needed; submit the code with the credentials to complete login.

### Students

All student operations require an admin JWT.

| Method | Path | Description | Success |
| --- | --- | --- | --- |
| `POST` | `/api/students` | Create a student | `201` |
| `GET` | `/api/students` | List students | `200` |
| `DELETE` | `/api/students` | Delete all students | `200` |
| `GET` | `/api/students/{id}` | Get a student by ID | `200` |
| `PUT` | `/api/students/{id}` | Replace all fields for a student | `200` |
| `DELETE` | `/api/students/{id}` | Delete a student by ID | `200` |

Create and update requests use this JSON shape:

```json
{
  "name": "John Doe",
  "email": "<STUDENT_EMAIL>",
  "age": 21
}
```

The `id` path parameter is the student's integer ID. Student responses include `id`, `name`, `email`, and `age`. Updates require all three input fields.

## Authentication and errors

The login endpoint returns a JWT in the `token` field. Protected operations expect it in the HTTP `Authorization` header:

```http
Authorization: Bearer <JWT_TOKEN>
```

The values shown in examples are placeholders. Never paste real passwords, JWTs, reset tokens, or signing secrets into documentation or source control.

Common error responses include `400` for invalid input, `401` for missing or invalid authentication, and `500` for server-side failures. Updating a student that does not exist returns `404`.
