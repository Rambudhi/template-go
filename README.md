# Notes On Using This Template

- Modify the `banner` as you see fit (in `main.go`)
- I have prepared a bootstrap script that can properly replace the go module name to suit your new project name.

```bash
./bootstrap.sh "gitlab.com/your-new-project/name"

# re-initialize git for your project
rm -rf .git
git init -b main
```

# Template Structure

If you are a developer that is only concerned with the business logic, here are the rule of thumbs for the important files:

- `internal/infrastructure` : defines the external application that should be wrapped for easier API calls. This includes databases, message queues, or external API calls.
- `internal/infrastructure/container`: is the heart of the application. Some people call it `dependency injector` because it contains all the dependency the app needs. You can pass the `container` object around to instantiate services, etc.
- `internal/domain` : defines your application entity & repository. This template uses the repository pattern. `entity` should only be used for definition, do not implement behaviour here. Repository handles the CRUD operation for each entities. 1 entity = 1 repository.
- `internal/usecase` : defines your business logic. Your business implementation goes here
- `internal/server/handler` : defines your API handler. Should you need an HTTP handler for your `usecase`, define it here
  - `internal/server/handler/router.go` : defines your HTTP endpoints
- `internal/worker/handler` : defines your `kafka` worker. Should you need a message queueing / worker for your `usecase`, define the event handler here.
  - `internal/worker/handler/router.go` : defines your topic routing for the `kafka`. The topics are set & validatedin `container.go`, and they should also be defined in `.env`
- `internal/pkg/utils` : defines common utility functions that may be used across multiple packages / `usecases`. If the function is specific for a single `usecase` and is only used by that `usecase`, then do not put those in `utils` to avoid cluttering.
- `internal/pkg/log` : defines the logging functionality. The logger is meant to be used as a global logger (you just call `log.Info()`), and are not exposed to public workspace. If you need a specific usecase of a logger with different metadata attached, use `log.Init()` to create a new one.
- `internal/pkg/rest` : defines a HTTP client wrapper that makes it easier to send HTTP calls to external APIs.

# Logging

These values will be automatically injected by the `AttachLoggingMetadata()` middlewares (there are implementations for the `worker` & `http server`).Which makes tracing easier.

- `x_app_name`: comes from `.env`
- `x_app_version`: comes from `.env`
- `x_app_port`: comes from `.env`
- `x_app_tag`: is automatically parsed when running compiled binaries. The value will be the commit hash. See `Makefile` & `Dockerfile` to get more idea on how to inject those values.
- `x_app_thread_id`: is some kind of request ID, that identifies the unique request journey

```json
{
  "time": "2025-11-22T20:27:23.024553+07:00",
  "level": "INFO",
  "msg": "HTTP-TRAFFIC",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-11-22",
  "x_app_port": "8200",
  "x_app_thread_id": "01KANVYXMGEDZ03MFXFA05G5RM",
  "method": "GET",
  "path": "/v1/example/unauthorized",
  "header": { "Accept": ["*/*"], "User-Agent": ["curl/8.9.1"] },
  "request": "",
  "response": "{\"status\":\"401\",\"message\":\"Unauthorized\",\"data\":null,\"errors\":null}",
  "status": 200,
  "lag": "10.541µs"
}
```

# Mark a request as Unauthorized, Invalid Request, or Forbidden

You can mark a request as "unauthorized", "invalid request" or "forbidden", by calling `c.Set()`. Currently defined verbs are:

- `unauthorized`
- `invalid-format`
- `forbidden`
- `route-not-found` : this is exclusively used by the `NoRoute()` middleware

```go
// inside the handler
c.Set("unauthorized", true)
c.Error(err1) // attach an additional error
c.Error(err2) // attach an additional error #2
c.Abort() // ALWAYS ABORT & RETURN IMMEDIATELY TO PREVENT
return // BODY WRITTEN MULTIPLE TIMES BY PENDING HANDLERS

// or
c.Set("invalid-format", true)
c.Abort() // ALWAYS ABORT & RETURN IMMEDIATELY TO PREVENT
return // BODY WRITTEN MULTIPLE TIMES BY PENDING HANDLERS

// or
c.Set("forbidden", true)
c.Abort() // ALWAYS ABORT & RETURN IMMEDIATELY TO PREVENT
return // BODY WRITTEN MULTIPLE TIMES BY PENDING HANDLERS
```

This template implements centralized error handling via `ErrorHandler()` middleware. Which will catch all `c.Set()` calls & set the response automatically to the appropriate response. You SHOULD NOT:

- call `c.Set()` when you have already called `c.JSON()` / `c.AbortWithStatusJSON()` previously in your handler
- call `c.Error()` when you have already called `c.JSON()` / `c.AbortWithStatusJSON()` previously in your handler

## Sample Response

```json
{
  "status": "401",
  "message": "Unauthorized",
  "data": null,
  "errors": [
    "this is additional error #1",
    "another one is additional error #2"
  ]
}
```

Log:

```json
{
  "time": "2025-11-22T20:15:17.91229+07:00",
  "level": "INFO",
  "msg": "HTTP-TRAFFIC",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-11-22",
  "x_app_port": "8200",
  "x_app_thread_id": "01KANV8SGR8PRST431VTND5EN1",
  "method": "GET",
  "path": "/v1/example/protected/ping",
  "header": { "Accept": ["*/*"], "User-Agent": ["curl/8.9.1"] },
  "request": "",
  "response": "{\"status\":\"401\",\"message\":\"Unauthorized\",\"data\":null,\"errors\":[\"this is additional error #1\",\"another one is additional error #2\"]}",
  "status": 200,
  "lag": "86.792µs"
}
```

# Automatic Recovery with Recovery Middleware

This middleware will also include the Request ID for tracing (`x_app_thread_id`)

**sample response**

```json
{
  "status": "99",
  "message": "Something went wrong",
  "data": null,
  "errors": ["ERRORTRACE: 01KANW344RXV1N3ZV6AFSNCFTN"]
}
```

**logging** (has the entire stack trace)

```json
{
  "time": "2025-11-22T20:29:40.761361+07:00",
  "level": "ERROR",
  "msg": "PanicRecovery application panicked",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-11-22",
  "x_app_port": "8200",
  "x_app_thread_id": "01KANW344RXV1N3ZV6AFSNCFTN",
  "x_data_1": "un un something panicked!",
  "x_data_2": "goroutine 422 [running]: ....." /* truncated */
}
```

# Masking Feature

## Automatic Request Masking

The request & response will be automatically masked if any of the request key matches the values defined in `request_masking.go`. This also works with any common `Content-Type` (JSON, form url, etc...)

**Sample Log**

```bash
curl --request POST http://localhost:8200/v1/example/sensitive-fields -d '{"creditCard": "1258125125", "cvc": "0129581275", "password": "01982501295", "pin": "123456"}' -H 'Content-Type: application/json' -H 'Authorization: Bearer aslfkasjlfkaslfaksjfas0192851275182576125' -H 'Authorization-Customer: Bearer asldkj102984125llaksjd'
```

```json
/* you can still access the values */
{
  "time": "2025-12-21T08:06:46.964024+07:00",
  "level": "INFO",
  "msg": "can still access the values here",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-12-21",
  "x_app_port": "8200",
  "x_app_thread_id": "01KCZ73P1K91CF9Q521W3A7K1H"
}
{
  "time": "2025-12-21T08:06:46.964059+07:00",
  "level": "INFO",
  "msg": "password",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-12-21",
  "x_app_port": "8200",
  "x_app_thread_id": "01KCZ73P1K91CF9Q521W3A7K1H",
  "x_data_1": "01982501295"
}
{
  "time": "2025-12-21T08:06:46.964067+07:00",
  "level": "INFO",
  "msg": "cvc",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-12-21",
  "x_app_port": "8200",
  "x_app_thread_id": "01KCZ73P1K91CF9Q521W3A7K1H",
  "x_data_1": "0129581275"
}

/ * actual request log */
{
  "time": "2025-12-27T10:43:26.652776+07:00",
  "level": "INFO",
  "msg": "HTTP-TRAFFIC",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-12-27",
  "x_app_port": "8200",
  "x_app_thread_id": "01KDEYEVDNJ28199RVJ14WCGV3",
  "target_component": "self",
  "method": "POST",
  "path": "/v1/example/sensitive-fields",
  "header": {
    "Accept": [
      "*/*"
    ],
    "Authorization": [
      "Bearer asl**********"
    ],
    "Authorization-Customer": [
      "Bearer asl**********"
    ],
    "Content-Length": [
      "93"
    ],
    "Content-Type": [
      "application/json"
    ],
    "User-Agent": [
      "curl/8.9.1"
    ]
  },
  "request": "{\"creditCard\":\"******5125\",\"cvc\":\"****MASKED****\",\"password\":\"****MASKED****\",\"pin\":\"****MASKED****\"}",
  "response": "{\"creditCard\":\"*********************7125\",\"credit_card\":\"****************7125\",\"message\":\"check the log\",\"password\":\"****MASKED****\",\"pin\":\"****MASKED****\",\"pwd\":\"****MASKED****\"}",
  "status": 200,
  "lag": "2.831417ms"
}
```

**Sample Log Form Encoded**

```json
/* note that '*' becomes %2A because of encoding */
{
  "time": "2025-12-21T07:55:00.136958+07:00",
  "level": "INFO",
  "msg": "HTTP-TRAFFIC",
  "x_app_name": "template",
  "x_app_version": "1.0.0",
  "x_app_tag": "UNKNOWN-2025-12-21",
  "x_app_port": "8200",
  "x_app_thread_id": "01KCZ6E3S8RZJFJPP10P03BZNM",
  "target_component": "self",
  "method": "-H",
  "path": "/v1/example/sensitive-fields",
  "header": {
    "Accept": ["*/*"],
    "Content-Length": ["93"],
    "Content-Type": ["application/x-www-form-urlencoded"],
    "User-Agent": ["curl/8.9.1"]
  },
  "request": "%7B%22creditCard%22%3A+%221258125125%22%2C+%22cvc%22%3A+%220129581275%22%2C+%22password%22%3A+%2201982501295%22%2C+%22pin%22%3A+%22123456%22%7D=%2A%2A%2A%2AMASKED%2A%2A%2A%2A",
  "response": "{\"data\":null,\"errors\":null,\"message\":\"Unknown endpoint\",\"status\":\"404\"}",
  "status": 200,
  "lag": "87.917µs"
}
```

## Standalone Masking Utility

The standalone masking utility is also publicly available in `internal/pkg/utils/masking.go`. Currently there are 3 functions: `MaskBeginning`, `MaskEnd`, `MaskAll`.
