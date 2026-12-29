# Greetings

Greetings is the reference domain for the controller/service split. `controller.go` exposes `GET /greetings/{name}` and delegates to `service.go`, which builds and logs the greeting. Keep greeting behavior in the service and expected transport failures in the controller. This domain does not own health checks, request logging, or tracing.
