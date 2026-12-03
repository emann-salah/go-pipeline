# Go-Pipeline | CI/CD & DevSecOps Pipeline with Jenkins

A CI/CD pipeline built with Jenkins that automates testing, code quality analysis, container security scanning, Docker image building, smoke testing, and publishing to Docker Hub.

The project shows how quality and security checks can be built into the delivery process, so that only tested and verified Docker images are published.

## Project Overview

The pipeline is a Jenkins Declarative Pipeline for a minimal Go web service. Each run:

- Runs unit tests and generates a code coverage report.
- Performs static code analysis with SonarQube.
- Enforces code quality through a SonarQube Quality Gate.
- Builds a lightweight Docker image using a multi-stage build.
- Scans the image for vulnerabilities with Trivy.
- Fails the pipeline if any CRITICAL vulnerability is found.
- Runs a container smoke test.
- Publishes the verified image to Docker Hub.

## Architecture

```text
             Developer
                 |
                 | Git Push
                 v
            GitHub Repo
                 |
                 | Jenkins pulls the code
                 | 
                 v
          Jenkins Pipeline
                 |
                 v
             Checkout
                 |
                 v
          Unit Tests + Coverage
                 |
                 v
          SonarQube Analysis
                 |
                 v
            Quality Gate
                 |
          +------+------+
          |             |
        PASS           FAIL
          |             |
          v             v
      Docker Build    Pipeline
          |            Aborted
          v
       Trivy Scan
          |
     +----+----+
     |         |
   PASS      CRITICAL
     |         |
     v         v
  Smoke Test  Pipeline
     |        Failed
     v
  Docker Hub
     |
     v
eman768/go-pipeline
```

## CI/CD Pipeline Stages

| Stage | Description |
|---|---|
| Checkout | Clones the application source code from GitHub. |
| Unit Tests | Executes Go tests and generates coverage reports. |
| SonarQube Analysis | Performs static code analysis. |
| Quality Gate | Waits for SonarQube results and stops the pipeline if the gate fails. |
| Docker Build | Builds a lightweight image using a multi-stage Dockerfile. |
| Trivy Scan | Scans the Docker image for HIGH and CRITICAL vulnerabilities. |
| Smoke Test | Runs the container and verifies the `/health` endpoint. |
| Docker Hub Push | Publishes the verified image to Docker Hub. |

## DevSecOps & Security

### Trivy Vulnerability Scanning

Trivy scans the Docker image and reports HIGH and CRITICAL vulnerabilities.

Security policy enforced by the pipeline:

- HIGH and CRITICAL findings are always reported in the build log.
- The pipeline fails when at least one CRITICAL vulnerability is detected.

### Vulnerability Reduction

The first scan found vulnerabilities in the base images and in the Go binary. They were reduced by upgrading the Go and Alpine base images to supported versions.

| Metric | Before | After |
|---|---:|---:|
| Base Images | Go 1.22 / Alpine 3.20 | Go 1.27 / Alpine 3.24 |
| Total Vulnerabilities | 28 | 4 |
| CRITICAL | 1 | 0 |
| Go Binary Vulnerabilities | 26 | 0 |

**Result:** reduced the reported HIGH and CRITICAL vulnerabilities from 28 to 4 and eliminated all CRITICAL findings in this scan.


### SonarQube Code Quality

- Unit test coverage: 77.8%
- Quality Gate: Passed

The pipeline stops automatically if the Quality Gate fails.

## Docker Image

The application uses a multi-stage Docker build to produce a lightweight runtime image that runs as a non-root user.

**Published image:** `eman768/go-pipeline` 

```bash
docker pull eman768/go-pipeline:latest
docker run -d --name go-pipeline -p 3000:3000 eman768/go-pipeline:latest
```

## Application

A minimal Go web service with two HTTP endpoints.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Returns the application health status. |
| GET | `/calculate?x=4&y=6` | Returns the sum of two numbers. |

Health check response:

```json
{ "status": "ok" }
```

Calculate response for `GET /calculate?x=4&y=6`:

```json
{ "x": 4, "y": 6, "result": 10 }
```

The application listens on port `3000` by default. Set the `PORT` environment variable to change it.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend application |
| Jenkins | CI/CD automation |
| Groovy | Declarative Pipeline syntax |
| SonarQube | Static code analysis and Quality Gate |
| Trivy | Container vulnerability scanning |
| Docker | Containerization (multi-stage build) |
| Docker Compose | Running Jenkins and SonarQube locally |
| Docker Hub | Container image registry |
| GitHub | Source code management |

## Getting Started

Prerequisites: Go, Docker, Git.

```bash
git clone https://github.com/emann-salah/go-pipeline.git
cd go-pipeline

# run the tests
go test ./... -cover

# run locally
go run .
curl http://localhost:3000/health
curl "http://localhost:3000/calculate?x=4&y=6"

# or run with Docker
docker build -t go-pipeline .
docker run -d --name go-pipeline -p 3000:3000 go-pipeline
```
