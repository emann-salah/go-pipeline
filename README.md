# go-pipeline

A small Go web service used as the target of a CI/CD pipeline
(Jenkins, SonarQube, Trivy, Docker, Terraform on AWS).

## Endpoints
| Method | Path | Description |
|---|---|---|
| GET | `/health` | Liveness check, returns `{"status":"ok"}` |
| GET | `/calculate?x=4&y=6` | Returns `{"x":4,"y":6,"result":10}` |

## Run locally
```bash
go test ./... -cover
go run .
curl localhost:3000/health
curl "localhost:3000/calculate?x=4&y=6"
```
The port can be changed with the `PORT` environment variable.
