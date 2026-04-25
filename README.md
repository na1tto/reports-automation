# Regulatory Report Generator

Technical demo in Go that simulates a simple regulatory CSV report generator based on fictional payment transactions.

The goal is to show a small, objective implementation with a polished user experience, using a stack close to the GOTH ecosystem: Go on the backend, HTML on the frontend, HTMX for interactivity, and Tailwind CSS for styling.

## Concept

The application displays a payment transactions table with:

- ID
- Amount
- Date
- Status

When the user clicks **Generate CSV Report**, the frontend sends a `POST` request through HTMX. While the report is being processed, the UI shows a loading indicator. When the job is done, the server returns an HTML fragment with a download link for the generated CSV file.

## Stack

- **Go**
- **net/http**
- **html/template**
- **encoding/csv**
- **HTMX**
- **Tailwind CSS via CDN**

## Engineering Highlight

CSV generation runs inside a **goroutine**, and the result is returned through a **channel**.

This model simulates a heavier automation task, such as data consolidation, regulatory validation, or audit file generation. In a real system, this approach makes it easier to evolve toward asynchronous processing, queues, workers, and concurrent report execution.

## Run Locally

```bash
go run ./cmd/report-automation
```

Then open:

```text
http://localhost:8080
```

## Run Tests

```bash
go test ./...
```

## Structure

```text
.
├── cmd/
│   └── report-automation/
│       └── main.go              # Application entrypoint
├── internal/
│   ├── app/                     # HTTP composition, routes, and handlers
│   ├── format/                  # Formatting helpers
│   ├── report/                  # CSV report generation service
│   └── transaction/             # Domain model, repository, and sample data
├── web/
│   └── templates/
│       └── index.html           # HTML interface with HTMX and Tailwind
├── go.mod
└── README.md
```

The directory layout follows the common Go project structure popularized by `golang-standards/project-layout`: `cmd` for application entrypoints, `internal` for private application code, and `web` for web assets/templates.

## Routes

- `GET /` - renders the main interface
- `POST /reports` - generates the CSV report and returns the download link
- `GET /downloads/{file}` - serves the generated CSV file

## Notes

This project is intentionally simple for technical demonstration purposes. It avoids heavy backend frameworks and prioritizes clarity, organization, and idiomatic Go.

The architecture is separated by responsibility to make future changes easier, such as replacing the in-memory repository with a database, adding new report formats, or moving report generation to a processing queue.
