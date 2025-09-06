# resumapi

This project is an AWS Lambda function in Go that serves API Gateway GET requests and reads from DynamoDB.

## Packaging and deployment

You can deploy using either the custom runtime (`provided.al2`) with a `bootstrap` binary, or the legacy `go1.x` runtime with a `main` handler binary.

### Option A — Custom runtime (recommended): `provided.al2`

1. Build and package (PowerShell):
   - Run `./scripts/build-lambda.ps1 -Runtime provided.al2 -Arch amd64` (or `arm64` to match your Lambda function architecture).
   - This creates `bootstrap.zip` at the repo root.
2. Create/Update Lambda:
   - Runtime: `provided.al2`.
   - Architecture: match the build (`amd64` or `arm64`).
   - Upload `bootstrap.zip` as the function code.
   - Handler: ignored for custom runtime.
3. Set environment variables:
   - `DYNAMO_TABLE`: your DynamoDB table name.

### Option B — Managed runtime: `go1.x`

1. Build and package (PowerShell):
   - Run `./scripts/build-lambda.ps1 -Runtime go1.x -Arch amd64` (or `arm64`).
   - This creates `main.zip` at the repo root.
2. Create/Update Lambda:
   - Runtime: `go1.x`.
   - Architecture: match the build.
   - Upload `main.zip`.
   - Handler: `main`.

## Common errors

- Runtime.InvalidEntrypoint / Couldn't find bootstrap(s): Your ZIP didn't contain a `bootstrap` file at the root when using `provided.al2`, or you uploaded a folder instead of the file. Ensure the ZIP root contains exactly the `bootstrap` binary for custom runtime, or `main` for `go1.x` with handler set accordingly.
- Architecture mismatch: If your Lambda is `arm64`, build with `-Arch arm64`.
- Missing env var: Set `DYNAMO_TABLE` in Lambda configuration.

## Local build quick reference

- Custom runtime: builds `bootstrap` and `bootstrap.zip`.
- Managed runtime: builds `main` and `main.zip`.

