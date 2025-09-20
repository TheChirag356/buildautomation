FROM alpine:latest

ENV SERVICE_NAME "{{ .ServiceName }}"
ENV SERVICE_TYPE "{{ .ServiceType }}"

{{ range .Dockerfile.PreInstallCommands }}
{{.}}
{{end}}

{{ .Dockerfile.InstallCommand }}

{{ range .Dockerfile.PostInstallCommands }}
{{.}}
{{end}}

RUN "/bin/bash"