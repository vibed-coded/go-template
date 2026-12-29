# Notes

This domain demonstrates writing and reading a note. `controller.go` maps HTTP requests and responses, `service.go` owns use cases and logging, and `repository.go` owns PostgreSQL statements. Database pool configuration, migrations, and health checks are application concerns. Repositories return `ErrUnavailable` only for operational failures; unexpected errors remain generic 500 responses.
