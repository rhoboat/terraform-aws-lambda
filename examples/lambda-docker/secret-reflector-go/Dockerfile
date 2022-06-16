# This expects the GitHub Token to be passed in as a Buildkit secret. Refer to
# https://docs.docker.com/develop/develop-images/build_enhancements/#new-docker-build-secret-information for more
# information.
# Example command: docker build --secret id=github-token,env=GITHUB_OAUTH_TOKEN --tag gruntwork/lambdafn .
#
# Note that this Dockerfile uses multi-stage builds to separate the entrypoint binary building stage from the final
# lambda image. This avoids the need to setup a go build system in the Lambda python container.
#
# Create the run-lambda-entrypoint docker entrypoint utility
FROM golang:1.18 AS builder

ARG modules_tag=v0.19.3
ARG modules_branch

# If the secret is not defined, make it clear to the user.
RUN --mount=type=secret,id=github-token if [ -z "$(cat /run/secrets/github-token)" ]; then echo "ERROR: You must pass a GitHub PAT as a docker secret named github-token."; exit 1; fi

RUN apt-get -qq update \
    && apt-get -yqq install upx curl

RUN --mount=type=secret,id=github-token \
      curl -Ls https://raw.githubusercontent.com/gruntwork-io/gruntwork-installer/master/bootstrap-gruntwork-installer.sh | \
        bash /dev/stdin --version 'v0.0.38' --no-sudo 'true' \
    && GITHUB_OAUTH_TOKEN="$(cat /run/secrets/github-token)" gruntwork-install \
      --repo "https://github.com/gruntwork-io/terraform-aws-lambda" \
      --module-name "run-lambda-entrypoint" \
      --tag "$modules_tag" --branch "$modules_branch"

RUN curl -sLo /usr/local/bin/aws-lambda-rie \
      https://github.com/aws/aws-lambda-runtime-interface-emulator/releases/download/v1.6/aws-lambda-rie \
    && chmod +x /usr/local/bin/aws-lambda-rie

WORKDIR /usr/src/build
COPY main.go go.mod go.sum ./
# Build binary and strip and pack symbols to minify it.
RUN CGO_ENABLED=0 go build -o bin/main . \
    && strip bin/main \
    && upx -q -9 bin/main \
    && chmod +x bin/main


# Build Stage 2
# Bundle the artifact into a lambda function container
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/local/bin/run-lambda-entrypoint /run-lambda-entrypoint
COPY --from=builder /usr/local/bin/aws-lambda-rie /aws-lambda-rie
COPY --from=builder /usr/src/build/bin/main /main

ENTRYPOINT ["/run-lambda-entrypoint", "--rie-path", "/aws-lambda-rie", "--entrypoint", "/main"]

ENV HOME /root
ENV USER root
