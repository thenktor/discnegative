FROM mcr.microsoft.com/devcontainers/go:2-1.27-bookworm

RUN apt update && apt install -y libmpv-dev gcc libegl1-mesa-dev xorg-dev acl
RUN usermod -aG audio vscode

USER vscode
RUN go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14
